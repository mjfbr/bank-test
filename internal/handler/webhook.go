package handler

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"time"

	eventSDK "github.com/starkbank/sdk-go/starkbank/event"
	"github.com/starkinfra/core-go/starkcore/user/user"

	"github.com/mjfbr/bank-test/internal/models"
	"github.com/mjfbr/bank-test/internal/repository"
	"github.com/mjfbr/bank-test/internal/starkbank"
)

type WebhookHandler struct {
	user           user.User
	transferClient *starkbank.TransferClient
	invoiceClient  *starkbank.InvoiceClient
	invoiceRepo    *repository.InvoiceRepo
	transferRepo   *repository.TransferRepo
	log            *slog.Logger
}

func NewWebhook(
	u user.User,
	tc *starkbank.TransferClient,
	ic *starkbank.InvoiceClient,
	ir *repository.InvoiceRepo,
	tr *repository.TransferRepo,
	log *slog.Logger,
) *WebhookHandler {
	return &WebhookHandler{
		user:           u,
		transferClient: tc,
		invoiceClient:  ic,
		invoiceRepo:    ir,
		transferRepo:   tr,
		log:            log,
	}
}

// ServeHTTP recebe o POST enviado pela Stark Bank.
func (h *WebhookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "bad body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	signature := r.Header.Get("Digital-Signature")
	if signature == "" {
		http.Error(w, "missing signature", http.StatusUnauthorized)
		return
	}

	parsed, sdkErr := eventSDK.Parse(string(body), signature, h.user)
	if sdkErr.Errors != nil {
		h.log.Warn("webhook: assinatura inválida", "err", sdkErr.Errors)
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}

	event, ok := parsed.(eventSDK.Event)
	if !ok {
		h.log.Error("webhook: tipo inesperado ao parsear evento")
		http.Error(w, "internal", http.StatusInternalServerError)
		return
	}

	h.log.Info("webhook recebido",
		"id", event.Id, "subscription", event.Subscription)

	// Só nos interessa o evento de invoice paga.
	if event.Subscription != "invoice" {
		w.WriteHeader(http.StatusOK)
		return
	}

	invoiceID, logType, ok := extractInvoiceRef(event.Log)
	if !ok {
		h.log.Warn("webhook: log de invoice sem id, ignorando")
		w.WriteHeader(http.StatusOK)
		return
	}
	if logType != "credited" && logType != "paid" {
		// Outros logs (created, updated) não nos interessam.
		w.WriteHeader(http.StatusOK)
		return
	}

	// Como o log traz o valor, mas queremos ter certeza absoluta e evitar
	// condições de corrida, buscamos a invoice fresca na API.
	inv, err := h.invoiceClient.Get(invoiceID)
	if err != nil {
		h.log.Error("webhook: falha ao buscar invoice", "id", invoiceID, "err", err)
		// 500 → Stark Bank vai reenviar. Bom, porque foi erro transitório.
		http.Error(w, "internal", http.StatusInternalServerError)
		return
	}

	ctx := r.Context()
	if err := h.processPaidInvoice(ctx, inv); err != nil {
		h.log.Error("webhook: falha ao processar invoice paga",
			"id", invoiceID, "err", err)
		http.Error(w, "internal", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *WebhookHandler) processPaidInvoice(
	ctx context.Context, inv models.Invoice,
) error {
	// 1. Atualiza o registro no banco.
	if err := h.invoiceRepo.MarkPaid(
		ctx, inv.ID, inv.Amount, inv.Fee, timeNow(),
	); err != nil {
		return err
	}

	// 2. Se já existe transfer para essa invoice, nada a fazer.
	exists, err := h.transferRepo.ExistsForInvoice(ctx, inv.ID)
	if err != nil {
		return err
	}
	if exists {
		h.log.Info("transfer já existe para invoice, ignorando reentrega",
			"invoice_id", inv.ID)
		return nil
	}

	// 3. Calcula o valor líquido.
	net := inv.Amount - inv.Fee
	if net <= 0 {
		h.log.Warn("valor líquido <= 0, nada a transferir",
			"invoice_id", inv.ID, "amount", inv.Amount, "fee", inv.Fee)
		return nil
	}

	// 4. Cria a transfer via Stark Bank.
	t, err := h.transferClient.Send(net, inv.ID)
	if err != nil {
		return err
	}

	// 5. Persiste a transfer.
	if err := h.transferRepo.Save(ctx, t); err != nil {
		return err
	}
	h.log.Info("transfer criada com sucesso",
		"invoice_id", inv.ID, "transfer_id", t.ID, "amount", t.Amount)
	return nil
}

// extractInvoiceRef pega o Id da invoice e o type do log a partir do campo
// event.Log (que vem como map[string]interface{} do SDK).
// Faz marshal + unmarshal em uma estrutura estreita para não depender do
// tipo interno do SDK, que pode mudar.
func extractInvoiceRef(rawLog interface{}) (id, logType string, ok bool) {
	b, err := json.Marshal(rawLog)
	if err != nil {
		return "", "", false
	}
	var parsed struct {
		Type    string `json:"type"`
		Invoice struct {
			Id string `json:"id"`
		} `json:"invoice"`
	}
	if err := json.Unmarshal(b, &parsed); err != nil {
		return "", "", false
	}
	if parsed.Invoice.Id == "" {
		return "", "", false
	}
	return parsed.Invoice.Id, parsed.Type, true
}

// timeNow é isolado para permitir stub em testes.
var timeNow = func() (t time.Time) {
	return time.Now().UTC()
}
