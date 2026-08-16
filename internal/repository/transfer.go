package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mjfbr/bank-test/internal/models"
)

type TransferRepo struct {
	pool *pgxpool.Pool
}

func NewTransferRepo(pool *pgxpool.Pool) *TransferRepo {
	return &TransferRepo{pool: pool}
}

// ExistsForInvoice retorna true se já existe uma transfer criada para o invoice.
// Isso evita transferir duas vezes se o webhook for reentregue.
func (r *TransferRepo) ExistsForInvoice(ctx context.Context, invoiceID string) (bool, error) {
	const q = `SELECT 1 FROM transfers WHERE invoice_id=$1`
	var one int
	err := r.pool.QueryRow(ctx, q, invoiceID).Scan(&one)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (r *TransferRepo) Save(ctx context.Context, t models.Transfer) error {
	const q = `
        INSERT INTO transfers (id, invoice_id, amount, status, external_id)
        VALUES ($1, $2, $3, $4, $5)
        ON CONFLICT (id) DO UPDATE SET status = EXCLUDED.status
    `
	_, err := r.pool.Exec(ctx, q,
		t.ID, t.InvoiceID, t.Amount, t.Status, t.ExternalID,
	)
	return err
}
