package payment

import (
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/audit"
	security "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/security"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/metadata"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/payments/payment/payment_enums"
)

// Payment is the order-level record of money received against an order.
type Payment struct {
	ID          string      `json:"id"`
	OrderNumber string      `json:"order_number"`
	Amount      money.Money `json:"amount"`

	Method            payment_enums.PaymentMethod       `json:"method"`
	Status            payment_enums.PaymentRecordStatus `json:"status"`
	Provider          string                            `json:"provider,omitempty"`
	ProviderReference *PaymentReference                 `json:"provider_reference,omitempty"`

	// TenderPlanID, TenderPartID, TenderKey and TenderSequence link a
	// payment to the part of a POS split-tender plan it collected
	// (order.TenderPlanSnapshot.PlanID and the part's PartID, TenderKey and
	// Sequence). Amount is then the part's exact Amount. All four are absent
	// on a payment that is not part of a split tender.
	TenderPlanID   string `json:"tender_plan_id,omitempty"`
	TenderPartID   string `json:"tender_part_id,omitempty"`
	TenderKey      string `json:"tender_key,omitempty"`
	TenderSequence int    `json:"tender_sequence,omitempty"`

	// ProcessorFee and NetAmount are the payment processor's transaction
	// fee and the settled amount net of that fee (e.g. from the Stripe
	// balance transaction). Present only when the processor reports them.
	ProcessorFee *money.Money `json:"processor_fee,omitempty"`
	NetAmount    *money.Money `json:"net_amount,omitempty"`

	// Charge facts copied from the processor (e.g. the Stripe charge and its
	// balance transaction). Every field is optional and present only when the
	// processor reports it. Card holds the brand, last four digits, funding,
	// issuing country and wallet; FeeDetails is the fee breakdown behind
	// ProcessorFee; AvailableOn is when the net amount becomes available for
	// payout; Risk is the processor's risk outcome; Checks are the card
	// verification results; ReceiptURL is the processor-hosted receipt.
	Card        *PaymentCardDetails    `json:"card,omitempty"`
	FeeDetails  []PaymentFeeDetail     `json:"fee_details,omitempty"`
	AvailableOn *time.Time             `json:"available_on,omitempty"`
	Risk        *PaymentRiskAssessment `json:"risk,omitempty"`
	Checks      *PaymentCardChecks     `json:"checks,omitempty"`
	ReceiptURL  string                 `json:"receipt_url,omitempty"`

	// Terminal linkage, populated for eftpos / moto / cashout methods.
	TerminalID            string `json:"terminal_id,omitempty"`
	TerminalTransactionID string `json:"terminal_transaction_id,omitempty"`

	// Component breakdown in the same currency as Amount. Each is
	// optional and zero-valued when not applicable to the method.
	TipAmount       *money.Money `json:"tip_amount,omitempty"`
	SurchargeAmount *money.Money `json:"surcharge_amount,omitempty"`
	CashoutAmount   *money.Money `json:"cashout_amount,omitempty"`
	MOTOAmount      *money.Money `json:"moto_amount,omitempty"`

	// Receipt strings exactly as returned by the terminal. Optional;
	// when present, the POS is expected to print or store them.
	MerchantReceipt string `json:"merchant_receipt,omitempty"`
	CustomerReceipt string `json:"customer_receipt,omitempty"`

	// RecoveryDecision is the merchant's manual answer when the terminal
	// outcome stayed unknown after provider status checks.
	RecoveryDecision payment_enums.RecoveryDecision `json:"recovery_decision,omitempty"`

	// CaptureTiming preserves provider evidence separately from record PaidAt.
	CaptureTiming *CaptureTimingEvidence  `json:"capture_timing,omitempty"`
	PaidAt        *time.Time              `json:"paid_at,omitempty"`
	RefundedAt    *time.Time              `json:"refunded_at,omitempty"`
	RefundAmount  *money.Money            `json:"refund_amount,omitempty"`
	RefundReason  string                  `json:"refund_reason,omitempty"`
	Metadata      metadata.Metadata       `json:"metadata,omitempty"`
	History       []security.HistoryEntry `json:"history,omitempty"`
	// Correction is set once staff correct the payment's amount or method in
	// place; absent means the payment was never corrected.
	Correction *PaymentCorrectionSummary `json:"correction,omitempty"`
	audit.AuditFields
	security.DataProtectionFields
}
