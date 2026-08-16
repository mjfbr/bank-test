package starkbank

import (
	"fmt"

	transferSDK "github.com/starkbank/sdk-go/starkbank/transfer"
	"github.com/starkinfra/core-go/starkcore/user/user"

	"github.com/mjfbr/bank-test/internal/models"
)

// Conta destino fixa exigida pelo desafio.
const (
	DestBankCode      = "20018183"
	DestBranchCode    = "0001"
	DestAccountNumber = "6341320293482496"
	DestAccountType   = "payment"
	DestName          = "Stark Bank S.A."
	DestTaxID         = "20.018.183/0001-80"
)

type TransferClient struct {
	user user.User
}

func NewTransferClient(u user.User) *TransferClient {
	return &TransferClient{user: u}
}

// Send envia amount (centavos) para a conta fixa do desafio,
// usando invoiceID como ExternalId para idempotência.
func (c *TransferClient) Send(amount int64, invoiceID string) (models.Transfer, error) {
	payload := []transferSDK.Transfer{
		{
			Amount:        int(amount),
			Name:          DestName,
			TaxId:         DestTaxID,
			BankCode:      DestBankCode,
			BranchCode:    DestBranchCode,
			AccountNumber: DestAccountNumber,
			AccountType:   DestAccountType,
			ExternalId:    invoiceID,
			Tags:          []string{"challenge", "invoice/" + invoiceID},
		},
	}

	created, sdkErr := transferSDK.Create(payload, c.user)
	if sdkErr.Errors != nil {
		return models.Transfer{}, fmt.Errorf("transfer.Create: %+v", sdkErr.Errors)
	}
	if len(created) == 0 {
		return models.Transfer{}, fmt.Errorf("transfer.Create retornou vazio")
	}
	t := created[0]

	m := models.Transfer{
		ID:         t.Id,
		InvoiceID:  invoiceID,
		Amount:     int64(t.Amount),
		Status:     t.Status,
		ExternalID: t.ExternalId,
	}
	if t.Created != nil {
		m.CreatedAt = *t.Created
	}
	return m, nil
}
