package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mjfbr/bank-test/internal/config"
	"github.com/mjfbr/bank-test/internal/handler"
	"github.com/mjfbr/bank-test/internal/repository"
	"github.com/mjfbr/bank-test/internal/scheduler"
	"github.com/mjfbr/bank-test/internal/starkbank"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		log.Error("config", "err", err)
		os.Exit(1)
	}

	// Contexto que cancela em SIGINT/SIGTERM
	ctx, stop := signal.NotifyContext(
		context.Background(), syscall.SIGINT, syscall.SIGTERM,
	)
	defer stop()

	// ------- StarkBank user -------
	user, err := starkbank.NewProjectUser(
		cfg.Environment, cfg.ProjectID, cfg.PrivateKeyPath,
	)
	if err != nil {
		log.Error("starkbank user", "err", err)
		os.Exit(1)
	}

	invoiceClient := starkbank.NewInvoiceClient(user)
	transferClient := starkbank.NewTransferClient(user)

	// ------- Postgres -------
	pool, err := repository.NewPool(ctx, cfg.DatabaseURL, "migrations/001_init.sql")
	if err != nil {
		log.Error("db", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	invoiceRepo := repository.NewInvoiceRepo(pool)
	transferRepo := repository.NewTransferRepo(pool)

	// ------- Scheduler -------
	sch := scheduler.New(scheduler.Config{
		MinPerBatch: cfg.InvoiceMinPerBatch,
		MaxPerBatch: cfg.InvoiceMaxPerBatch,
		Interval:    cfg.InvoiceInterval,
		Duration:    cfg.InvoiceTotalDur,
	}, invoiceClient, invoiceRepo, log)

	go sch.Run(ctx)

	// ------- HTTP -------
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	webhookHandler := handler.NewWebhook(
		user, transferClient, invoiceClient,
		invoiceRepo, transferRepo, log,
	)
	mux.Handle("POST /webhook", webhookHandler)

	srv := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Info("http listening", "port", cfg.HTTPPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("http", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	log.Info("desligando servidor")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}
