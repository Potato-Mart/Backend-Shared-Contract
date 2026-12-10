package payments_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
	analytics "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/insights/sales"
	event "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/payments"
)

// TestRefundFactCarriesOptionalRevenueFields locks the v53.73 refund members:
// set, they round-trip; unset, they are absent, so stored facts keep their
// content hash.
func TestRefundFactCarriesOptionalRevenueFields(t *testing.T) {
	at := time.Date(2026, 12, 10, 1, 2, 3, 0, time.UTC)
	aud := func(minor int64) *money.Money { return &money.Money{AmountMinor: minor, Currency: "AUD"} }
	fact := event.RefundFact{
		FactID: "refund_completed:r-1", RefundID: "r-1", OrderNumber: "SO-1", Status: "completed", Amount: *aud(1_210), FactOccurredAt: at,
		ReasonCode: "damaged", MerchandiseNet: aud(1_000), MerchandiseTax: aud(100), ShippingAmount: aud(110),
		TaxEvidence: event.RefundTaxEvidenceLineApportioned, GiftCardSale: true, Channel: "online", BuyerType: "retail",
		Items: []analytics.RefundItemFact{{Amount: *aud(1_100), AmountExTax: aud(1_000), TaxAmount: aud(100)}},
	}
	payload, err := json.Marshal(fact)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded event.RefundFact
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.ReasonCode != "damaged" || decoded.MerchandiseNet == nil || decoded.MerchandiseNet.AmountMinor != 1_000 ||
		decoded.MerchandiseTax == nil || decoded.MerchandiseTax.AmountMinor != 100 || decoded.ShippingAmount == nil ||
		decoded.ShippingAmount.AmountMinor != 110 || decoded.TaxEvidence != "line_apportioned" || !decoded.GiftCardSale ||
		decoded.Channel != "online" || decoded.BuyerType != "retail" {
		t.Fatalf("refund revenue fields did not round-trip: %s", payload)
	}
	if item := decoded.Items[0]; item.AmountExTax == nil || item.AmountExTax.AmountMinor != 1_000 || item.TaxAmount == nil || item.TaxAmount.AmountMinor != 100 {
		t.Fatalf("refund item tax fields did not round-trip: %s", payload)
	}

	legacy := event.RefundFact{
		FactID: "refund_completed:r-1", RefundID: "r-1", OrderNumber: "SO-1", Status: "completed", Amount: *aud(1_210), FactOccurredAt: at,
		Items: []analytics.RefundItemFact{{Amount: *aud(1_100)}},
	}
	payload, err = json.Marshal(legacy)
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(payload, &object); err != nil {
		t.Fatalf("unmarshal legacy: %v", err)
	}
	for _, key := range []string{"reason_code", "merchandise_net", "merchandise_tax", "shipping_amount", "tax_evidence", "gift_card_sale", "channel", "buyer_type"} {
		if _, ok := object[key]; ok {
			t.Fatalf("legacy refund fact emits %s: %s", key, payload)
		}
	}
	var items []map[string]json.RawMessage
	if err := json.Unmarshal(object["items"], &items); err != nil {
		t.Fatalf("unmarshal legacy items: %v", err)
	}
	for _, key := range []string{"amount_ex_tax", "tax_amount"} {
		if _, ok := items[0][key]; ok {
			t.Fatalf("legacy refund item emits %s: %s", key, payload)
		}
	}
}

// TestPaymentFactCarriesOptionalFailureCategory locks failure_category: set on
// a failed payment it round-trips, and it is absent otherwise.
func TestPaymentFactCarriesOptionalFailureCategory(t *testing.T) {
	at := time.Date(2026, 12, 10, 1, 2, 3, 0, time.UTC)
	fact := event.PaymentFact{
		FactID: "payment_failed:p-1", PaymentID: "p-1", OrderNumber: "SO-1", Status: "failed",
		Amount: money.Money{AmountMinor: 1_210, Currency: "AUD"}, FactOccurredAt: at, FailureCategory: "insufficient_funds",
	}
	payload, err := json.Marshal(fact)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var decoded event.PaymentFact
	if err := json.Unmarshal(payload, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if decoded.FailureCategory != "insufficient_funds" {
		t.Fatalf("failure_category did not round-trip: %s", payload)
	}
	fact.FailureCategory = ""
	payload, err = json.Marshal(fact)
	if err != nil {
		t.Fatalf("marshal without category: %v", err)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(payload, &object); err != nil {
		t.Fatalf("unmarshal without category: %v", err)
	}
	if _, ok := object["failure_category"]; ok {
		t.Fatalf("payment fact emits empty failure_category: %s", payload)
	}
}
