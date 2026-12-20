package tsetmc

// CapitalizationChange describes an exchange capitalization change record.
type CapitalizationChange struct {
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// Instrument is the published instrument (instrument).
	Instrument *InstrumentReference `json:"instrument"`
	// MarketCapToday is the published market cap today (marketCapToday).
	MarketCapToday Decimal `json:"marketCapToday"`
	// MarketCapYesterday is the published market cap yesterday (marketCapYesterday).
	MarketCapYesterday Decimal `json:"marketCapYesterday"`
	// Change is the published change (change).
	Change Decimal `json:"change"`
}

// ContractActivity describes an exchange contract activity record.
type ContractActivity struct {
	// ContractName is the published contract name (contractName).
	ContractName string `json:"contractName"`
	// TradeCount is the published trade count.
	TradeCount Count `json:"zTotTran"`
	// Value is the traded value in Iranian rials.
	Value Decimal `json:"qTotCap"`
	// Volume is the volume traded in instrument units.
	Volume Count `json:"qTotTran"`
}

// ExchangeMessage describes an exchange exchange message record.
type ExchangeMessage struct {
	// ID is the exchange supervisor message identifier.
	ID int64 `json:"tseMsgIdn"`
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"dEven"`
	// Time is the exchange time of day as HHMMSS.
	Time ClockTime `json:"hEven"`
	// Title is the published message title.
	Title string `json:"tseTitle"`
	// Text is the published message body.
	Text string `json:"tseDesc"`
	// Flow is the TSETMC market flow code.
	Flow Flow `json:"flow"`
}

// InstrumentEPS describes an exchange instrumenteps record.
type InstrumentEPS struct {
	// EPSValue is the published eps value (epsValue).
	EPSValue *Decimal `json:"epsValue"`
	// EstimatedEPS is the published estimated eps (estimatedEPS).
	EstimatedEPS *Decimal `json:"estimatedEPS"`
	// SectorPE is the published sector pe (sectorPE).
	SectorPE Decimal `json:"sectorPE"`
	// Psr is the published psr (psr).
	Psr Decimal `json:"psr"`
}

// InstrumentIdentity describes the exchange identity of an instrument with sector metadata.
type InstrumentIdentity struct {
	// Sector is the published sector (sector).
	Sector InstrumentSector `json:"sector"`
	// SubSector is the published sub sector (subSector).
	SubSector InstrumentSubSector `json:"subSector"`
	// Mnemonic is the exchange security mnemonic.
	Mnemonic string `json:"cValMne"`
	// EnglishName is the English or Latin display name.
	EnglishName string `json:"lVal18"`
	// IssuerCode is the exchange issuer code.
	IssuerCode string `json:"cSocCSAC"`
	// IssuerName is the exchange issuer display name.
	IssuerName string `json:"lSoc30"`
	// MarketCode is the upstream market classification code.
	MarketCode string `json:"yMarNSC"`
	// InstrumentKindCode is the upstream instrument classification code.
	InstrumentKindCode string `json:"yVal"`
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// Name is the instrument or issuer display name.
	Name string `json:"lVal30"`
	// Symbol is the trading symbol as published by TSETMC.
	Symbol Symbol `json:"lVal18AFC"`
	// Flow is the TSETMC market flow code.
	Flow Flow `json:"flow"`
	// ISIN is the security ISIN, when supplied.
	ISIN ISIN `json:"cIsin"`
	// SharesOutstanding is the published outstanding share count.
	SharesOutstanding Count `json:"zTitad"`
	// BaseVolume is the base volume in instrument units.
	BaseVolume Count `json:"baseVol"`
	// InstrumentID is the exchange instrument identifier.
	InstrumentID InstrumentID `json:"instrumentID"`
	// BoardCode is the upstream listing board code.
	BoardCode string `json:"cgrValCot"`
	// CompanyClassCode is the upstream company classification code.
	CompanyClassCode string `json:"cComVal"`
	// LastDate is the upstream last-date indicator. Zero can be a placeholder.
	LastDate int64 `json:"lastDate"`
	// SourceID is the upstream market source identifier.
	SourceID SourceID `json:"sourceID"`
	// FlowName is the display name of the market flow.
	FlowName string `json:"flowTitle"`
	// BoardName is the published listing board name.
	BoardName string `json:"cgrValCotTitle"`
}

// InstrumentInfo describes the current upstream profile of an instrument.
type InstrumentInfo struct {
	// EPS is the published eps (eps).
	EPS InstrumentEPS `json:"eps"`
	// Sector is the published sector (sector).
	Sector InstrumentSector `json:"sector"`
	// StaticThreshold is the published static threshold (staticThreshold).
	StaticThreshold PriceThreshold `json:"staticThreshold"`
	// MinWeek is the published min week (minWeek).
	MinWeek Decimal `json:"minWeek"`
	// MaxWeek is the published max week (maxWeek).
	MaxWeek Decimal `json:"maxWeek"`
	// MinYear is the published min year (minYear).
	MinYear Decimal `json:"minYear"`
	// MaxYear is the published max year (maxYear).
	MaxYear Decimal `json:"maxYear"`
	// QTotTran5JAvg is the published q tot tran5 javg (qTotTran5JAvg).
	QTotTran5JAvg Decimal `json:"qTotTran5JAvg"`
	// KAjCapValCpsIdx is the published k aj cap val cps idx (kAjCapValCpsIdx).
	KAjCapValCpsIdx string `json:"kAjCapValCpsIdx"`
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"dEven"`
	// TopInst is the published top inst (topInst).
	TopInst int64 `json:"topInst"`
	// FaraDesc is the published fara desc (faraDesc).
	FaraDesc string `json:"faraDesc"`
	// ContractSize is the published contract size (contractSize).
	ContractSize int64 `json:"contractSize"`
	// NAV is the published nav (nav).
	NAV Decimal `json:"nav"`
	// UnderSupervision is the published under supervision (underSupervision).
	UnderSupervision int64 `json:"underSupervision"`
	// ETFIssuedUnit is the published etf issued unit (etfIssuedUnit).
	ETFIssuedUnit Decimal `json:"etfIssuedUnit"`
	// ETFUnitDeven is the published etf unit deven (etfUnitDeven).
	ETFUnitDeven Date `json:"etfUnitDeven"`
	// Mnemonic is the exchange security mnemonic.
	Mnemonic *string `json:"cValMne"`
	// EnglishName is the English or Latin display name.
	EnglishName string `json:"lVal18"`
	// IssuerCode is the exchange issuer code.
	IssuerCode *string `json:"cSocCSAC"`
	// IssuerName is the exchange issuer display name.
	IssuerName *string `json:"lSoc30"`
	// MarketCode is the upstream market classification code.
	MarketCode *string `json:"yMarNSC"`
	// InstrumentKindCode is the upstream instrument classification code.
	InstrumentKindCode string `json:"yVal"`
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// Name is the instrument or issuer display name.
	Name string `json:"lVal30"`
	// Symbol is the trading symbol as published by TSETMC.
	Symbol Symbol `json:"lVal18AFC"`
	// Flow is the TSETMC market flow code.
	Flow Flow `json:"flow"`
	// ISIN is the security ISIN, when supplied.
	ISIN ISIN `json:"cIsin"`
	// SharesOutstanding is the published outstanding share count.
	SharesOutstanding Count `json:"zTitad"`
	// BaseVolume is the base volume in instrument units.
	BaseVolume Count `json:"baseVol"`
	// InstrumentID is the exchange instrument identifier.
	InstrumentID InstrumentID `json:"instrumentID"`
	// BoardCode is the upstream listing board code.
	BoardCode string `json:"cgrValCot"`
	// CompanyClassCode is the upstream company classification code.
	CompanyClassCode string `json:"cComVal"`
	// LastDate is the upstream last-date indicator. Zero can be a placeholder.
	LastDate int64 `json:"lastDate"`
	// SourceID is the upstream market source identifier.
	SourceID SourceID `json:"sourceID"`
	// FlowName is the display name of the market flow.
	FlowName string `json:"flowTitle"`
	// BoardName is the published listing board name.
	BoardName string `json:"cgrValCotTitle"`
}

// InstrumentMatch describes an exchange instrument match record.
type InstrumentMatch struct {
	// InsCode2 is the second related trading-line code returned by search.
	InsCode2 InsCode `json:"insCode2"`
	// InsCode3 is the third related trading-line code returned by search.
	InsCode3 InsCode `json:"insCode3"`
	// InsCode4 is the fourth related trading-line code returned by search.
	InsCode4 InsCode `json:"insCode4"`
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// Name is the instrument or issuer display name.
	Name string `json:"lVal30"`
	// Symbol is the trading symbol as published by TSETMC.
	Symbol Symbol `json:"lVal18AFC"`
	// Flow is the TSETMC market flow code.
	Flow Flow `json:"flow"`
	// ISIN is the security ISIN, when supplied.
	ISIN *ISIN `json:"cIsin"`
	// SharesOutstanding is the published outstanding share count.
	SharesOutstanding Count `json:"zTitad"`
	// BaseVolume is the base volume in instrument units.
	BaseVolume Count `json:"baseVol"`
	// InstrumentID is the exchange instrument identifier.
	InstrumentID *InstrumentID `json:"instrumentID"`
	// BoardCode is the upstream listing board code.
	BoardCode string `json:"cgrValCot"`
	// CompanyClassCode is the upstream company classification code.
	CompanyClassCode *string `json:"cComVal"`
	// LastDate is the upstream last-date indicator. Zero can be a placeholder.
	LastDate int64 `json:"lastDate"`
	// SourceID is the upstream market source identifier.
	SourceID SourceID `json:"sourceID"`
	// FlowName is the display name of the market flow.
	FlowName string `json:"flowTitle"`
	// BoardName is the published listing board name.
	BoardName string `json:"cgrValCotTitle"`
}

// InstrumentReference describes the exchange identity and classification of a trading line.
type InstrumentReference struct {
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// Name is the instrument or issuer display name.
	Name string `json:"lVal30"`
	// Symbol is the trading symbol as published by TSETMC.
	Symbol Symbol `json:"lVal18AFC"`
	// Flow is the TSETMC market flow code.
	Flow Flow `json:"flow"`
	// ISIN is the security ISIN, when supplied.
	ISIN *ISIN `json:"cIsin"`
	// SharesOutstanding is the published outstanding share count.
	SharesOutstanding Count `json:"zTitad"`
	// BaseVolume is the base volume in instrument units.
	BaseVolume Count `json:"baseVol"`
	// InstrumentID is the exchange instrument identifier.
	InstrumentID *InstrumentID `json:"instrumentID"`
	// BoardCode is the upstream listing board code.
	BoardCode *string `json:"cgrValCot"`
	// CompanyClassCode is the upstream company classification code.
	CompanyClassCode *string `json:"cComVal"`
	// LastDate is the upstream last-date indicator. Zero can be a placeholder.
	LastDate int64 `json:"lastDate"`
	// SourceID is the upstream market source identifier.
	SourceID SourceID `json:"sourceID"`
	// FlowName is the display name of the market flow.
	FlowName *string `json:"flowTitle"`
	// BoardName is the published listing board name.
	BoardName *string `json:"cgrValCotTitle"`
	// Mnemonic is the exchange security mnemonic.
	Mnemonic *string `json:"cValMne"`
	// EnglishName is the English or Latin display name.
	EnglishName *string `json:"lVal18"`
	// IssuerCode is the exchange issuer code.
	IssuerCode *string `json:"cSocCSAC"`
	// IssuerName is the exchange issuer display name.
	IssuerName *string `json:"lSoc30"`
	// MarketCode is the upstream market classification code.
	MarketCode *string `json:"yMarNSC"`
	// InstrumentKindCode is the upstream instrument classification code.
	InstrumentKindCode *string `json:"yVal"`
}

// InstrumentSector describes an exchange instrument sector record.
type InstrumentSector struct {
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"dEven"`
	// SectorCode is the exchange sector code.
	SectorCode SectorCode `json:"cSecVal"`
	// SectorName is the exchange sector display name.
	SectorName string `json:"lSecVal"`
}

// InstrumentStatistic describes an exchange instrument statistic record.
type InstrumentStatistic struct {
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// DataType is the published data type (dataType).
	DataType int64 `json:"dataType"`
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"dEven"`
	// DataValue is the published data value (dataValue).
	DataValue string `json:"dataValue"`
	// DataTypeDesc is the published data type desc (dataTypeDesc).
	DataTypeDesc *string `json:"dataTypeDesc"`
	// PartitionCode is the published partition code (partitionCode).
	PartitionCode int64 `json:"partitionCode"`
}

// InstrumentSubSector describes an exchange instrument sub sector record.
type InstrumentSubSector struct {
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"dEven"`
	// SectorCode is the exchange sector code.
	SectorCode *SectorCode `json:"cSecVal"`
	// CSoSecVal is the published c so sec val (cSoSecVal).
	CSoSecVal int64 `json:"cSoSecVal"`
	// LSoSecVal is the published l so sec val (lSoSecVal).
	LSoSecVal string `json:"lSoSecVal"`
}

// MarketOverview describes an exchange market overview record.
type MarketOverview struct {
	// LastDataDEven is the published last data deven (lastDataDEven).
	LastDataDEven Date `json:"lastDataDEven"`
	// LastDataHEven is the published last data heven (lastDataHEven).
	LastDataHEven ClockTime `json:"lastDataHEven"`
	// IndexLastValue is the published index last value (indexLastValue).
	IndexLastValue Decimal `json:"indexLastValue"`
	// IndexChange is the published index change (indexChange).
	IndexChange Decimal `json:"indexChange"`
	// IndexEqualWeightedLastValue is the published index equal weighted last value (indexEqualWeightedLastValue).
	IndexEqualWeightedLastValue Decimal `json:"indexEqualWeightedLastValue"`
	// IndexEqualWeightedChange is the published index equal weighted change (indexEqualWeightedChange).
	IndexEqualWeightedChange Decimal `json:"indexEqualWeightedChange"`
	// MarketActivityDEven is the published market activity deven (marketActivityDEven).
	MarketActivityDEven Date `json:"marketActivityDEven"`
	// MarketActivityHEven is the published market activity heven (marketActivityHEven).
	MarketActivityHEven ClockTime `json:"marketActivityHEven"`
	// MarketActivityZTotTran is the published market activity ztot tran (marketActivityZTotTran).
	MarketActivityZTotTran int64 `json:"marketActivityZTotTran"`
	// MarketActivityQTotCap is the published market activity qtot cap (marketActivityQTotCap).
	MarketActivityQTotCap Decimal `json:"marketActivityQTotCap"`
	// MarketActivityQTotTran is the published market activity qtot tran (marketActivityQTotTran).
	MarketActivityQTotTran Decimal `json:"marketActivityQTotTran"`
	// MarketState is the published market state (marketState).
	MarketState string `json:"marketState"`
	// MarketValue is the published market value (marketValue).
	MarketValue Decimal `json:"marketValue"`
	// MarketValueBase is the published market value base (marketValueBase).
	MarketValueBase Decimal `json:"marketValueBase"`
	// MarketStateTitle is the published market state title (marketStateTitle).
	MarketStateTitle string `json:"marketStateTitle"`
}

// MarketValuePoint describes an exchange market value point record.
type MarketValuePoint struct {
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"deven"`
	// MarketCap is the published market cap (marketCap).
	MarketCap Decimal `json:"marketCap"`
}

// PriceAdjustment describes an exchange price adjustment record.
type PriceAdjustment struct {
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"dEven"`
	// Close is the official closing or current calculated closing price in rials.
	Close Decimal `json:"pClosing"`
	// UnadjustedClose is the unadjusted reference closing price in rials.
	UnadjustedClose Decimal `json:"pClosingNotAdjusted"`
	// CorporateTypeCode is the published corporate type code (corporateTypeCode).
	CorporateTypeCode *int64 `json:"corporateTypeCode"`
	// Instrument is the published instrument (instrument).
	Instrument *InstrumentReference `json:"instrument"`
}

// PriceThreshold describes an exchange price threshold record.
type PriceThreshold struct {
	// InsCode is the TSETMC trading-line identifier.
	InsCode *InsCode `json:"insCode"`
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"dEven"`
	// Time is the exchange time of day as HHMMSS.
	Time ClockTime `json:"hEven"`
	// MaximumPrice is the upper price limit in rials.
	MaximumPrice Decimal `json:"psGelStaMax"`
	// MinimumPrice is the lower price limit in rials.
	MinimumPrice Decimal `json:"psGelStaMin"`
}

// Quote describes the latest published instrument price and trading status.
type Quote struct {
	// InstrumentState is the published instrument state (instrumentState).
	InstrumentState *TradingState `json:"instrumentState"`
	// Instrument is the published instrument (instrument).
	Instrument *InstrumentReference `json:"instrument"`
	// LastHEven is the published last heven (lastHEven).
	LastHEven ClockTime `json:"lastHEven"`
	// FinalLastDate is the published final last date (finalLastDate).
	FinalLastDate Date `json:"finalLastDate"`
	// NVT is the published nvt (nvt).
	NVT Decimal `json:"nvt"`
	// OpenInterest is the open position count reported by the provider.
	OpenInterest int64 `json:"mop"`
	// RedemptionNAV is the published redemption net asset value in rials.
	RedemptionNAV Decimal `json:"pRedTran"`
	// ThirtyDayClosingHistory is the published thirty day closing history (thirtyDayClosingHistory).
	ThirtyDayClosingHistory []ClosingSnapshot `json:"thirtyDayClosingHistory"`
	// PriceChange is the upstream change from the reference price in rials.
	PriceChange Decimal `json:"priceChange"`
	// Low is the lowest traded price in rials.
	Low Decimal `json:"priceMin"`
	// High is the highest traded price in rials.
	High Decimal `json:"priceMax"`
	// PreviousPrice is the prior session's exchange reference price in rials.
	PreviousPrice Decimal `json:"priceYesterday"`
	// Open is the first traded price in rials.
	Open Decimal `json:"priceFirst"`
	// Last is the upstream last-record flag.
	Last bool `json:"last"`
	// ID is the upstream record identifier.
	ID int64 `json:"id"`
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"dEven"`
	// Time is the exchange time of day as HHMMSS.
	Time ClockTime `json:"hEven"`
	// Close is the official closing or current calculated closing price in rials.
	Close Decimal `json:"pClosing"`
	// IClose is the upstream iClose status flag.
	IClose bool `json:"iClose"`
	// YClose is the upstream yClose status flag.
	YClose bool `json:"yClose"`
	// LastPrice is the price of the last trade in rials.
	LastPrice Decimal `json:"pDrCotVal"`
	// TradeCount is the published trade count.
	TradeCount Count `json:"zTotTran"`
	// Volume is the volume traded in instrument units.
	Volume Count `json:"qTotTran5J"`
	// Value is the traded value in Iranian rials.
	Value Decimal `json:"qTotCap"`
}

// ReferenceEntry describes an exchange reference entry record.
type ReferenceEntry struct {
	// ID is the upstream record identifier.
	ID int64 `json:"id"`
	// Code is the published code (code).
	Code int64 `json:"code"`
	// Type is the published type (type).
	Type string `json:"type"`
	// Name is the published name (name).
	Name string `json:"name"`
	// Description is the published description (description).
	Description string `json:"description"`
}

// SectorActivity describes an exchange sector activity record.
type SectorActivity struct {
	// Name is the instrument or issuer display name.
	Name string `json:"lVal30"`
	// MarketCap is the published market cap (marketCap).
	MarketCap Decimal `json:"marketCap"`
	// TradeCount is the published trade count.
	TradeCount Count `json:"zTotTran"`
	// Volume is the volume traded in instrument units.
	Volume Count `json:"qTotTran5J"`
	// Value is the traded value in Iranian rials.
	Value Decimal `json:"qTotCap"`
}

// SectorSummary describes an exchange sector summary record.
type SectorSummary struct {
	// SectorCode is the exchange sector code.
	SectorCode SectorCode `json:"cSecVal"`
	// SectorName is the exchange sector display name.
	SectorName string `json:"lSecVal"`
	// C1 is the published c1 (c1).
	C1 int64 `json:"c1"`
	// C2 is the published c2 (c2).
	C2 int64 `json:"c2"`
	// C3 is the published c3 (c3).
	C3 int64 `json:"c3"`
	// C4 is the published c4 (c4).
	C4 int64 `json:"c4"`
}

// ShareChange describes an exchange share change record.
type ShareChange struct {
	// ID is the upstream record identifier.
	ID int64 `json:"idn"`
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"dEven"`
	// NewShares is the reported new outstanding share count.
	NewShares Count `json:"numberOfShareNew"`
	// OldShares is the reported previous outstanding share count.
	OldShares Count `json:"numberOfShareOld"`
	// Name is the instrument or issuer display name.
	Name *string `json:"lVal30"`
	// Symbol is the trading symbol as published by TSETMC.
	Symbol *Symbol `json:"lVal18AFC"`
}

// Supervision describes an exchange supervision record.
type Supervision struct {
	// ID is the upstream record identifier.
	ID int64 `json:"id"`
	// UserName is the published user name (userName).
	UserName *string `json:"userName"`
	// InsCode is the TSETMC trading-line identifier.
	InsCode *InsCode `json:"insCode"`
	// InstrumentID is the exchange instrument identifier.
	InstrumentID *InstrumentID `json:"instrumentID"`
	// UnderSupervision is the published under supervision (underSupervision).
	UnderSupervision int64 `json:"underSupervision"`
	// AdditionalInfo is the published additional info (additionalInfo).
	AdditionalInfo *string `json:"additionalInfo"`
	// InsertionDateTime is the published insertion date time (insertionDateTime).
	InsertionDateTime string `json:"insertionDateTime"`
	// Reasons is the published reasons (reasons).
	Reasons string `json:"reasons"`
	// OriginUpdateDateTime is the published origin update date time (originUpdateDateTime).
	OriginUpdateDateTime *string `json:"originUpdateDateTime"`
	// Instrument is the published instrument (instrument).
	Instrument *InstrumentReference `json:"instrument"`
	// UnderSupervisionTitle is the published under supervision title (underSupervisionTitle).
	UnderSupervisionTitle *string `json:"underSupervisionTitle"`
}

// TradingState describes an exchange trading state record.
type TradingState struct {
	// ID is the upstream record identifier.
	ID int64 `json:"idn"`
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"dEven"`
	// Time is the exchange time of day as HHMMSS.
	Time ClockTime `json:"hEven"`
	// InsCode is the TSETMC trading-line identifier.
	InsCode *InsCode `json:"insCode"`
	// Symbol is the trading symbol as published by TSETMC.
	Symbol *Symbol `json:"lVal18AFC"`
	// Name is the instrument or issuer display name.
	Name *string `json:"lVal30"`
	// StateCode is the exchange trading-state code.
	StateCode string `json:"cEtaval"`
	// RealHeven is the published real heven (realHeven).
	RealHeven ClockTime `json:"realHeven"`
	// UnderSupervision is the published under supervision (underSupervision).
	UnderSupervision int64 `json:"underSupervision"`
	// StateName is the exchange trading-state label.
	StateName *string `json:"cEtavalTitle"`
}
