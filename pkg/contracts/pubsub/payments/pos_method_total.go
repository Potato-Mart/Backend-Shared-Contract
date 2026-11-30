package payments

import (
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/money"
)

// POSMethodTotal is one payment method's totals on a closed register session:
// Sales and Refunds taken by that method and Count, the number of payments.
type POSMethodTotal struct {
	Method  string      `json:"method"`
	Sales   money.Money `json:"sales"`
	Refunds money.Money `json:"refunds"`
	Count   int         `json:"count"`
}
