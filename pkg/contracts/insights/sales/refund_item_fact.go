package sales

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"

// RefundItemFact identifies quantities and value reversed by a completed
// line-level refund. Amount-only refunds intentionally carry no item rows.
type RefundItemFact struct {
	ProductFactDimensions
	Amount money.Money `json:"amount"`
	// AmountExTax is Amount before GST and TaxAmount the GST in it, scaled
	// from the refunded line's frozen tax. Omitted by producers that predate
	// them.
	AmountExTax *money.Money `json:"amount_ex_tax,omitempty"`
	TaxAmount   *money.Money `json:"tax_amount,omitempty"`
}
