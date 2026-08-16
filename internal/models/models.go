package models

import "time"

type Invoice struct {
	ID        string
	Amount    int64
	Name      string
	TaxID     string
	Status    string
	Fee       int64
	CreatedAt time.Time
	PaidAt    *time.Time
}

type Transfer struct {
	ID         string
	InvoiceID  string
	Amount     int64
	Status     string
	ExternalID string
	CreatedAt  time.Time
}
