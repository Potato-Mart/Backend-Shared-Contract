package warehouse_enums

// StockLocationReservePriority tells reservations which package form a stock
// location serves first. Supply ranks the locations of a depot by it before
// expiry: an EACH line takes stock from EACH locations first and a CASE line
// from CASE locations first; NO_PRIORITY locations rank between the two. An
// empty value reads as NO_PRIORITY. It is a staff setting per location and
// does not change which package forms the location accepts (HandlingMode).
type StockLocationReservePriority string

const (
	StockLocationReservePriorityCase       StockLocationReservePriority = "CASE"
	StockLocationReservePriorityEach       StockLocationReservePriority = "EACH"
	StockLocationReservePriorityNoPriority StockLocationReservePriority = "NO_PRIORITY"
)

func (p StockLocationReservePriority) IsValid() bool {
	switch p {
	case StockLocationReservePriorityCase, StockLocationReservePriorityEach, StockLocationReservePriorityNoPriority:
		return true
	}
	return false
}

func (p StockLocationReservePriority) String() string { return string(p) }
