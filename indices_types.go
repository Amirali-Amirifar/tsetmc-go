package tsetmc

// IndexContribution describes an exchange index contribution record.
type IndexContribution struct {
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// Instrument is the published instrument (instrument).
	Instrument *InstrumentReference `json:"instrument"`
	// Close is the official closing or current calculated closing price in rials.
	Close Decimal `json:"pClosing"`
	// Contribution is the instrument contribution in index points.
	Contribution Decimal `json:"instEffectValue"`
}

// IndexDay describes a daily observation of an exchange index.
type IndexDay struct {
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"dEven"`
	// Close is the published closing index level.
	Close Decimal `json:"xNivInuClMresIbs"`
	// Low is the published low index level.
	Low Decimal `json:"xNivInuPbMresIbs"`
	// High is the published high index level.
	High Decimal `json:"xNivInuPhMresIbs"`
}

// IndexObservation describes an exchange index observation record.
type IndexObservation struct {
	// InsCode is the TSETMC trading-line identifier.
	InsCode *InsCode `json:"insCode"`
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"dEven"`
	// Time is the exchange time of day as HHMMSS.
	Time ClockTime `json:"hEven"`
	// Level is the latest index level in the observation.
	Level Decimal `json:"xDrNivJIdx004"`
	// High is the highest index level reported for the observation.
	High Decimal `json:"xPhNivJIdx004"`
	// Low is the lowest index level reported for the observation.
	Low Decimal `json:"xPbNivJIdx004"`
	// ChangePercent is the provider-reported index change percentage.
	ChangePercent Decimal `json:"xVarIdxJRfV"`
	// Last is the upstream last-record flag.
	Last bool `json:"last"`
	// IndexChange is the published index change (indexChange).
	IndexChange Decimal `json:"indexChange"`
	// Name is the instrument or issuer display name.
	Name *string `json:"lVal30"`
	// C1 is the published c1 (c1).
	C1 int64 `json:"c1"`
	// C2 is the published c2 (c2).
	C2 int64 `json:"c2"`
	// C3 is the published c3 (c3).
	C3 int64 `json:"c3"`
	// C4 is the published c4 (c4).
	C4 int64 `json:"c4"`
}
