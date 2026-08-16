package starkbank

import (
	"fmt"
	"time"

	invoiceSDK "github.com/starkbank/sdk-go/starkbank/invoice"
	"github.com/starkinfra/core-go/starkcore/user/user"

	"github.com/mjfbr/bank-test/internal/models"
)

// InvoiceInput contém os dados mínimos para criar uma cobrança.
type InvoiceInput struct {
	Amount int64 // centavos
	Name   string
	TaxID  string
}

// InvoiceClient encapsula as operações de invoice do SDK.
type InvoiceClient struct {
	user user.User
}

func NewInvoiceClient(u user.User) *InvoiceClient {
	return &InvoiceClient{user: u}
}

// CreateBatch cria N invoices na Stark Bank em uma única chamada.
func (c *InvoiceClient) CreateBatch(inputs []InvoiceInput) ([]models.Invoice, error) {
	if len(inputs) == 0 {
		return nil, nil
	}

	due := time.Now().Add(24 * time.Hour)
	payload := make([]invoiceSDK.Invoice, 0, len(inputs))
	for _, in := range inputs {
		payload = append(payload, invoiceSDK.Invoice{
			Amount: int(in.Amount),
			Name:   in.Name,
			TaxId:  in.TaxID,
			Due:    &due,
			Tags:   []string{"challenge"},
		})
	}

	created, sdkErr := invoiceSDK.Create(payload, c.user)
	if sdkErr.Errors != nil {
		return nil, fmt.Errorf("invoice.Create: %+v", sdkErr.Errors)
	}

	out := make([]models.Invoice, 0, len(created))
	for _, inv := range created {
		m := models.Invoice{
			ID:     inv.Id,
			Amount: int64(inv.Amount),
			Name:   inv.Name,
			TaxID:  inv.TaxId,
			Status: inv.Status,
			Fee:    int64(inv.Fee),
		}
		if inv.Created != nil {
			m.CreatedAt = *inv.Created
		}
		out = append(out, m)
	}
	return out, nil
}

// Get busca uma invoice pelo ID. Útil para confirmar valores durante o webhook.
func (c *InvoiceClient) Get(id string) (models.Invoice, error) {
	inv, sdkErr := invoiceSDK.Get(id, c.user)
	if sdkErr.Errors != nil {
		return models.Invoice{}, fmt.Errorf("invoice.Get: %+v", sdkErr.Errors)
	}
	m := models.Invoice{
		ID:     inv.Id,
		Amount: int64(inv.Amount),
		Name:   inv.Name,
		TaxID:  inv.TaxId,
		Status: inv.Status,
		Fee:    int64(inv.Fee),
	}
	if inv.Created != nil {
		m.CreatedAt = *inv.Created
	}
	return m, nil
}
