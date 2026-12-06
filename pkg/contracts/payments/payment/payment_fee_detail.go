package payment

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"

// PaymentFeeDetail is one line of the processor's fee breakdown (Stripe
// balance_transaction.fee_details), e.g. type stripe_fee or tax. Type and
// Description are stored as the processor returns them; Amount is in the
// fee's own currency.
type PaymentFeeDetail struct {
	Type        string      `json:"type,omitempty"`
	Amount      money.Money `json:"amount"`
	Description string      `json:"description,omitempty"`
}
