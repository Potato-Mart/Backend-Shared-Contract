package payment_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	sales "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/payments/payment"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/payments/payment/payment_enums"
)

func TestPaymentChargeFactsRoundTrip(t *testing.T) {
	const fixture = `{"id":"pay_1","order_number":"MAMA261206ABC123","amount":{"amount_minor":4500,"currency":"AUD"},"method":"card","status":"completed","provider":"stripe","processor_fee":{"amount_minor":96,"currency":"AUD"},"net_amount":{"amount_minor":4404,"currency":"AUD"},"card":{"brand":"visa","last4":"4242","funding":"credit","country":"AU","wallet":"apple_pay"},"fee_details":[{"type":"stripe_fee","amount":{"amount_minor":87,"currency":"AUD"},"description":"Stripe processing fees"},{"type":"tax","amount":{"amount_minor":9,"currency":"AUD"},"description":"GST"}],"available_on":"2026-12-08T00:00:00Z","risk":{"level":"normal","score":0,"seller_message":"Payment complete.","network_status":"approved_by_network"},"checks":{"cvc_check":"pass","address_line1_check":"unchecked","address_postal_code_check":"pass","three_d_secure_result":"authenticated"},"receipt_url":"https://pay.stripe.com/receipts/example","created_at":"2026-12-06T00:00:00Z","updated_at":"2026-12-06T00:00:00Z"}`
	var payment sales.Payment
	if err := json.Unmarshal([]byte(fixture), &payment); err != nil {
		t.Fatal(err)
	}
	if payment.Card == nil || payment.Card.Last4 != "4242" || payment.Card.Wallet != "apple_pay" {
		t.Fatalf("card lost: %+v", payment.Card)
	}
	if len(payment.FeeDetails) != 2 || payment.FeeDetails[0].Amount.AmountMinor != 87 || payment.FeeDetails[1].Type != "tax" {
		t.Fatalf("fee details lost: %+v", payment.FeeDetails)
	}
	if payment.AvailableOn == nil || payment.AvailableOn.IsZero() {
		t.Fatal("available_on lost")
	}
	if payment.Risk == nil || payment.Risk.Score == nil || *payment.Risk.Score != 0 || payment.Risk.Level != "normal" {
		t.Fatalf("risk lost (a zero score must survive): %+v", payment.Risk)
	}
	if payment.Checks == nil || payment.Checks.ThreeDSecureResult != "authenticated" || payment.Checks.AddressLine1Check != "unchecked" {
		t.Fatalf("checks lost: %+v", payment.Checks)
	}
	encoded, err := json.Marshal(payment)
	if err != nil {
		t.Fatal(err)
	}
	var got, want map[string]any
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(fixture), &want); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("payment charge facts JSON changed:\n got: %s\nwant: %s", encoded, fixture)
	}
}

func TestPaymentWithoutChargeFactsOmitsThem(t *testing.T) {
	encoded, err := json.Marshal(sales.Payment{ID: "pay_2", OrderNumber: "MAMA261206ABC123", Method: payment_enums.PaymentMethodCash, Card: &sales.PaymentCardDetails{}, Risk: &sales.PaymentRiskAssessment{}})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"fee_details"`, `"available_on"`, `"checks"`, `"receipt_url"`, `"brand"`, `"wallet"`, `"score"`, `"level"`} {
		if strings.Contains(string(encoded), key) {
			t.Fatalf("payment JSON = %s, want %s omitted", encoded, key)
		}
	}
}
