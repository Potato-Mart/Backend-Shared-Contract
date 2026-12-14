package receipt

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/party"
	security "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"
	sales "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/orders/order"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/payments/merchant"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/payments/payment"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/payments/payment/payment_enums"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/promotion"
	"time"
)

// ReceiptSnapshot is the immutable customer receipt captured at sale
// completion. Lines, payment rows, and the issuer identity are frozen copies —
// later edits to the order, its payments, or the merchant profile never mutate
// an issued receipt.
//
// DocumentKind records what the document qualifies as. A digital receipt is
// always issued for a completed sale; "tax_invoice" is rendered only when the
// document qualifies, and Buyer is required when the market's tax-invoice
// threshold applies.
//
// BuyerContact is the buyer's name and phone as printed on the receipt, frozen
// from the order's customer (the phone falls back to the billing contact). It
// is present only when the sale has a known buyer with a name or phone, and
// its Email is never set. It is separate from Buyer, which stays the
// tax-invoice legal identity.
type ReceiptSnapshot struct {
	OrderNumber string    `json:"order_number"`
	MarketCode  string    `json:"market_code"`
	Revision    int64     `json:"revision"`
	IssuedAt    time.Time `json:"issued_at"`

	DocumentKind          payment_enums.DocumentKind          `json:"document_kind"`
	Issuer                merchant.MerchantLegalSnapshot      `json:"issuer"`
	Buyer                 *payment.BuyerLegalSnapshot         `json:"buyer,omitempty"`
	BuyerContact          *party.Recipient                    `json:"buyer_contact,omitempty"`
	Attribution           sales.POSAttribution                `json:"attribution"`
	Lines                 []ReceiptLine                       `json:"lines"`
	Subtotal              money.Money                         `json:"subtotal"`
	Tax                   money.Money                         `json:"tax"`
	Total                 money.Money                         `json:"total"`
	PaymentRows           []payment.CustomerPaymentAllocation `json:"payment_rows,omitempty"`
	PromotionApplications []promotion.PromotionApplication    `json:"promotion_applications"`
	// ManualDiscount is present only when the sale carried a cart-level
	// manual discount; it is shown once with its reason.
	ManualDiscount *ReceiptManualDiscount `json:"manual_discount,omitempty"`
	// CashRounding is present only when the sale was tendered entirely in
	// cash. Lines, Subtotal, Tax, and Total always stay at exact minor
	// units.
	CashRounding *CashRoundingSnapshot `json:"cash_rounding,omitempty"`
	// MixedGiftCashRounding is distinct from CashRounding. Producers must not
	// emit it until all affected consumers can validate and preserve this
	// evidence.
	MixedGiftCashRounding *MixedGiftCashRoundingSnapshot `json:"mixed_gift_cash_rounding,omitempty"`
	// SplitTenderCashRounding is present only when a POS split-tender sale
	// rounded its cash part. At most one of CashRounding,
	// MixedGiftCashRounding and SplitTenderCashRounding is present on a
	// receipt; the first two keep their meaning.
	SplitTenderCashRounding *SplitTenderCashRoundingSnapshot `json:"split_tender_cash_rounding,omitempty"`

	security.DataProtectionFields
}
