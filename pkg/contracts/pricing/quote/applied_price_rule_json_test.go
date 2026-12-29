package quote_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pricing/quote"
)

// The documented optional fields must stay optional on the wire.
func TestAppliedPriceRuleOmitsAbsentRuleIdentity(t *testing.T) {
	payload, err := json.Marshal(quote.AppliedPriceRule{Kind: "custom_pos", Exclusive: true})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, key := range []string{`"rule_id"`, `"rule_revision"`, `"factor_numerator"`, `"factor_denominator"`} {
		if strings.Contains(string(payload), key) {
			t.Errorf("rule without %s emits it: %s", key, payload)
		}
	}
	payload, err = json.Marshal(quote.AppliedPriceRule{Kind: "promotion:product_discount", RuleID: "promo-1", RuleRevision: 3})
	if err != nil {
		t.Fatalf("marshal promotion rule: %v", err)
	}
	if !strings.HasPrefix(string(payload), `{"kind":"promotion:product_discount","rule_id":"promo-1","rule_revision":3,`) {
		t.Errorf("promotion rule = %s", payload)
	}
}
