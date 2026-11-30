package order

// PlacedByStaff is set by Orders when a staff member placed the order on the
// buyer's behalf through a delegated wholesale session. It is staff evidence:
// staff and internal reads carry the record, while customer read models
// reduce it to a boolean and never expose who the staff member was.
type PlacedByStaff struct {
	UserID string `json:"user_id"`
	Email  string `json:"email,omitempty"`
}
