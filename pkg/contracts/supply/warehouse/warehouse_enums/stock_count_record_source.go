package warehouse_enums

// StockCountRecordSource names what produced a stock count record:
// location_count is a count applied directly at a location, count_request a
// count submitted for approval, and backfill a record rebuilt from past
// location count receipts.
type StockCountRecordSource string

const (
	StockCountRecordSourceLocationCount StockCountRecordSource = "location_count"
	StockCountRecordSourceCountRequest  StockCountRecordSource = "count_request"
	StockCountRecordSourceBackfill      StockCountRecordSource = "backfill"
)

func (s StockCountRecordSource) IsValid() bool {
	switch s {
	case StockCountRecordSourceLocationCount, StockCountRecordSourceCountRequest, StockCountRecordSourceBackfill:
		return true
	}
	return false
}

func (s StockCountRecordSource) String() string { return string(s) }
