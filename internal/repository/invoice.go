package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mjf/bank-test/internal/models"
)

type InvoiceRepo struct {
	pool *pgxpool.Pool
}

func NewInvoiceRepo(pool *pgxpool.Pool) *InvoiceRepo {
	return &InvoiceRepo{pool: pool}
}

func (r *InvoiceRepo) Save(ctx context.Context, inv models.Invoice) error {
	const q = `
        INSERT INTO invoices (id, amount, name, tax_id, status, fee)
        VALUES ($1, $2, $3, $4, $5, $6)
        ON CONFLICT (id) DO UPDATE
            SET amount = EXCLUDED.amount,
                status = EXCLUDED.status,
                fee    = EXCLUDED.fee
    `
	_, err := r.pool.Exec(ctx, q,
		inv.ID, inv.Amount, inv.Name, inv.TaxID, inv.Status, inv.Fee,
	)
	return err
}

func (r *InvoiceRepo) MarkPaid(ctx context.Context, id string, finalAmount, fee int64, at time.Time) error {
	const q = `
        UPDATE invoices SET status='paid', amount=$2, fee=$3, paid_at=$4 WHERE id=$1
    `
	_, err := r.pool.Exec(ctx, q, id, finalAmount, fee, at)
	return err
}
