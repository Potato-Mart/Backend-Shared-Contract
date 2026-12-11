package message_enums

// AudienceCustomerGroup is the customer group rule of a customer message
// audience. Insights decides which group a customer is in from their orders;
// each customer with a counted order is in exactly one group, and a customer
// with none is in no group.
type AudienceCustomerGroup string

const (
	AudienceCustomerGroupNew      AudienceCustomerGroup = "new"
	AudienceCustomerGroupRegular  AudienceCustomerGroup = "regular"
	AudienceCustomerGroupLoyal    AudienceCustomerGroup = "loyal"
	AudienceCustomerGroupSlipping AudienceCustomerGroup = "slipping"
	AudienceCustomerGroupLost     AudienceCustomerGroup = "lost"
)

// IsValid reports whether the value is a supported AudienceCustomerGroup.
func (v AudienceCustomerGroup) IsValid() bool {
	switch v {
	case AudienceCustomerGroupNew, AudienceCustomerGroupRegular, AudienceCustomerGroupLoyal,
		AudienceCustomerGroupSlipping, AudienceCustomerGroupLost:
		return true
	}
	return false
}

// String returns the wire value.
func (v AudienceCustomerGroup) String() string { return string(v) }
