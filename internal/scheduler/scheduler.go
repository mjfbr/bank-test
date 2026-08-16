package scheduler

import (
	"context"
	"log/slog"
	"math/rand"
	"time"

	"github.com/mjfbr/bank-test/internal/generator"
	"github.com/mjfbr/bank-test/internal/models"
	"github.com/mjfbr/bank-test/internal/repository"
	"github.com/mjfbr/bank-test/internal/starkbank"
)

type Scheduler struct {
	invoiceClient *starkbank.InvoiceClient
	invoiceRepo   *repository.InvoiceRepo
	log           *slog.Logger

	minPerBatch int
	maxPerBatch int
	interval    time.Duration
	duration    time.Duration
	rng         *rand.Rand
}

type Config struct {
	MinPerBatch int
	MaxPerBatch int
	Interval    time.Duration
	Duration    time.Duration
}

func New(
	cfg Config,
	ic *starkbank.InvoiceClient,
	ir *repository.InvoiceRepo,
	log *slog.Logger,
) *Scheduler {
	return &Scheduler{
		invoiceClient: ic,
		invoiceRepo:   ir,
		log:           log,
		minPerBatch:   cfg.MinPerBatch,
		maxPerBatch:   cfg.MaxPerBatch,
		interval:      cfg.Interval,
		duration:      cfg.Duration,
		rng:           rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Run bloqueia até acabar a duração ou ctx ser cancelado.
// Emite o primeiro batch imediatamente e depois a cada Interval.
func (s *Scheduler) Run(ctx context.Context) {
	deadline := time.Now().Add(s.duration)
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	// primeiro batch imediatamente
	s.emitBatch(ctx)

	for {
		select {
		case <-ctx.Done():
			s.log.Info("scheduler: ctx cancelado, saindo")
			return
		case now := <-ticker.C:
			if now.After(deadline) {
				s.log.Info("scheduler: duração completa, saindo")
				return
			}
			s.emitBatch(ctx)
		}
	}
}

// emitBatch calcula um n aleatório entre min e max, gera as pessoas,
// chama a Stark Bank e salva os resultados no banco.
func (s *Scheduler) emitBatch(ctx context.Context) {
	n := s.pickBatchSize()
	s.log.Info("emitindo batch de invoices", "n", n)

	inputs := make([]starkbank.InvoiceInput, 0, n)
	for i := 0; i < n; i++ {
		p := generator.Random(s.rng)
		inputs = append(inputs, starkbank.InvoiceInput{
			Amount: generator.RandomAmount(s.rng),
			Name:   p.Name,
			TaxID:  p.TaxID,
		})
	}

	created, err := s.invoiceClient.CreateBatch(inputs)
	if err != nil {
		s.log.Error("falha ao criar invoices", "err", err)
		return
	}

	for _, inv := range created {
		if err := s.invoiceRepo.Save(ctx, inv); err != nil {
			s.log.Error("falha ao salvar invoice", "id", inv.ID, "err", err)
			continue
		}
	}
	s.log.Info("batch salvo com sucesso", "count", len(created))
	_ = models.Invoice{} // manter import (silencia caso remova a linha)
}

// pickBatchSize retorna um inteiro em [min, max].
func (s *Scheduler) pickBatchSize() int {
	if s.maxPerBatch <= s.minPerBatch {
		return s.minPerBatch
	}
	return s.minPerBatch + s.rng.Intn(s.maxPerBatch-s.minPerBatch+1)
}
