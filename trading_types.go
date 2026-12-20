package tsetmc

// CalendarPrice describes an exchange calendar price record.
type CalendarPrice struct {
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"dEven"`
	// Close is the official closing or current calculated closing price in rials.
	Close Decimal `json:"pClosing"`
	// Volume is the volume traded in instrument units.
	Volume Count `json:"qTotTran5J"`
}

// ChartPrice describes an exchange chart price record.
type ChartPrice struct {
	// Timestamp is the cDN chart timestamp. Daily observations encode Solar Hijri dates as Unix seconds using the same numeric date in a Gregorian calendar.
	Timestamp ChartTimestamp `json:"dEven"`
	// LastPrice is the price of the last trade in rials.
	LastPrice Decimal `json:"pDrCotVal"`
	// Volume is the volume traded in instrument units.
	Volume Count `json:"qTotTran5J"`
	// Open is the first traded price in rials.
	Open Decimal `json:"priceFirst"`
	// Low is the lowest traded price in rials.
	Low Decimal `json:"priceMin"`
	// High is the highest traded price in rials.
	High Decimal `json:"priceMax"`
}

// ChartSymbol describes an exchange chart symbol record.
type ChartSymbol struct {
	// Symbol is the published symbol (symbol).
	Symbol string `json:"symbol"`
	// InsCode is the published full name (full_name).
	InsCode InsCode `json:"full_name"`
	// Description is the published description (description).
	Description string `json:"description"`
	// Type is the published type (type).
	Type string `json:"type"`
}

// ClientFlow describes a latest-session investor-class activity record.
type ClientFlow struct {
	// RetailBuyVolume is the published retail buy volume.
	RetailBuyVolume Count `json:"buy_I_Volume"`
	// InstitutionalBuyVolume is the published institutional buy volume.
	InstitutionalBuyVolume Count `json:"buy_N_Volume"`
	// DDDBuyVolume is the published ddd buy volume.
	DDDBuyVolume Count `json:"buy_DDD_Volume"`
	// RetailBuyCount is the published retail buy count.
	RetailBuyCount Count `json:"buy_CountI"`
	// InstitutionalBuyCount is the published institutional buy count.
	InstitutionalBuyCount Count `json:"buy_CountN"`
	// DDDBuyCount is the published ddd buy count.
	DDDBuyCount Count `json:"buy_CountDDD"`
	// RetailSellVolume is the published retail sell volume.
	RetailSellVolume Count `json:"sell_I_Volume"`
	// InstitutionalSellVolume is the published institutional sell volume.
	InstitutionalSellVolume Count `json:"sell_N_Volume"`
	// RetailSellCount is the published retail sell count.
	RetailSellCount Count `json:"sell_CountI"`
	// InstitutionalSellCount is the published institutional sell count.
	InstitutionalSellCount Count `json:"sell_CountN"`
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
}

// ClosingSnapshot describes an exchange update to market prices and trading totals.
type ClosingSnapshot struct {
	// ID is the upstream record identifier.
	ID int64 `json:"id"`
	// InsCode is the TSETMC trading-line identifier.
	InsCode *InsCode `json:"insCode"`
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

// DailyPrice describes an official end-of-day observation for an instrument.
type DailyPrice struct {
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

// HistoricalClientFlow describes a dated investor-class activity record.
type HistoricalClientFlow struct {
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"recDate"`
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// RetailBuyVolume is the published retail buy volume.
	RetailBuyVolume Count `json:"buy_I_Volume"`
	// InstitutionalBuyVolume is the published institutional buy volume.
	InstitutionalBuyVolume Count `json:"buy_N_Volume"`
	// RetailBuyValue is the published retail buy value.
	RetailBuyValue Decimal `json:"buy_I_Value"`
	// InstitutionalBuyValue is the published institutional buy value.
	InstitutionalBuyValue Decimal `json:"buy_N_Value"`
	// InstitutionalBuyCount is the published institutional buy count.
	InstitutionalBuyCount Count `json:"buy_N_Count"`
	// RetailSellVolume is the published retail sell volume.
	RetailSellVolume Count `json:"sell_I_Volume"`
	// RetailBuyCount is the published retail buy count.
	RetailBuyCount Count `json:"buy_I_Count"`
	// InstitutionalSellVolume is the published institutional sell volume.
	InstitutionalSellVolume Count `json:"sell_N_Volume"`
	// RetailSellValue is the published retail sell value.
	RetailSellValue Decimal `json:"sell_I_Value"`
	// InstitutionalSellValue is the published institutional sell value.
	InstitutionalSellValue Decimal `json:"sell_N_Value"`
	// InstitutionalSellCount is the published institutional sell count.
	InstitutionalSellCount Count `json:"sell_N_Count"`
	// RetailSellCount is the published retail sell count.
	RetailSellCount Count `json:"sell_I_Count"`
}

// IntradayBar describes an exchange intraday bar record.
type IntradayBar struct {
	// Time is the exchange time of day as HHMMSS.
	Time ClockTime `json:"hEven"`
	// Low is the published min price (minPrice).
	Low Decimal `json:"minPrice"`
	// High is the published max price (maxPrice).
	High Decimal `json:"maxPrice"`
	// Open is the published open price (openPrice).
	Open Decimal `json:"openPrice"`
	// Close is the published close price (closePrice).
	Close Decimal `json:"closePrice"`
	// Volume is the published volume (volume).
	Volume Count `json:"volume"`
}

// MarketDayPrice describes a traded instrument in the market-wide daily archive.
type MarketDayPrice struct {
	// InstrumentID is the exchange instrument identifier.
	InstrumentID InstrumentID `json:"instrumentID"`
	// Symbol is the trading symbol as published by TSETMC.
	Symbol Symbol `json:"lVal18AFC"`
	// Name is the instrument or issuer display name.
	Name string `json:"lVal30"`
	// Low is the lowest traded price in rials.
	Low Decimal `json:"priceMin"`
	// High is the highest traded price in rials.
	High Decimal `json:"priceMax"`
	// PreviousPrice is the prior session's exchange reference price in rials.
	PreviousPrice Decimal `json:"priceYesterday"`
	// Open is the first traded price in rials.
	Open Decimal `json:"priceFirst"`
	// PriceChange is the upstream change from the reference price in rials.
	PriceChange Decimal `json:"priceChange"`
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

// MarketWatchEntry describes an exchange market watch entry record.
type MarketWatchEntry struct {
	// Lva is the published lva (lva).
	Lva string `json:"lva"`
	// Lvc is the published lvc (lvc).
	Lvc string `json:"lvc"`
	// EPS is the published eps (eps).
	EPS Decimal `json:"eps"`
	// Pe is the published pe (pe).
	Pe *string `json:"pe"`
	// Pmd is the published pmd (pmd).
	Pmd Decimal `json:"pmd"`
	// Pmo is the published pmo (pmo).
	Pmo Decimal `json:"pmo"`
	// Qtj is the published qtj (qtj).
	Qtj Decimal `json:"qtj"`
	// Pdv is the published pdv (pdv).
	Pdv Decimal `json:"pdv"`
	// Ztt is the published ztt (ztt).
	Ztt Decimal `json:"ztt"`
	// Qtc is the published qtc (qtc).
	Qtc Decimal `json:"qtc"`
	// Bv is the published bv (bv).
	Bv Decimal `json:"bv"`
	// Pc is the published pc (pc).
	Pc Decimal `json:"pc"`
	// Pcpc is the published pcpc (pcpc).
	Pcpc Decimal `json:"pcpc"`
	// Pmn is the published pmn (pmn).
	Pmn Decimal `json:"pmn"`
	// Pmx is the published pmx (pmx).
	Pmx Decimal `json:"pmx"`
	// Py is the published py (py).
	Py Decimal `json:"py"`
	// Pf is the published pf (pf).
	Pf Decimal `json:"pf"`
	// Pcl is the published pcl (pcl).
	Pcl Decimal `json:"pcl"`
	// InstrumentKindCode is the upstream instrument classification code.
	InstrumentKindCode int64 `json:"yVal"`
	// Flow is the TSETMC market flow code.
	Flow Flow `json:"flow"`
	// Vc is the published vc (vc).
	Vc int64 `json:"vc"`
	// BoardCode is the upstream listing board code.
	BoardCode string `json:"cGrValCot"`
	// MarketCode is the upstream market classification code.
	MarketCode string `json:"yMarNSC"`
	// Csv is the published csv (csv).
	Csv string `json:"csv"`
	// InstrumentID is the exchange instrument identifier.
	InstrumentID InstrumentID `json:"insID"`
	// PMax is the published p max (pMax).
	PMax Decimal `json:"pMax"`
	// PMin is the published p min (pMin).
	PMin int64 `json:"pMin"`
	// Ztd is the published ztd (ztd).
	Ztd Decimal `json:"ztd"`
	// RedemptionNAV is the published redemption net asset value in rials.
	RedemptionNAV Decimal `json:"pRedTran"`
	// BuyOP is the published buy op (buyOP).
	BuyOP int64 `json:"buyOP"`
	// BlDs is the published bl ds (blDs).
	BlDs []OrderBookLevel `json:"blDs"`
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

// OrderBookLevel describes one published bid and offer level.
type OrderBookLevel struct {
	// Level is the one-based order-book level as supplied by the exchange.
	Level int64 `json:"number"`
	// BidQuantity is the buy quantity at the published level.
	BidQuantity Count `json:"qTitMeDem"`
	// BidOrderCount is the number of buy orders at the published level.
	BidOrderCount Count `json:"zOrdMeDem"`
	// BidPrice is the bid price in rials.
	BidPrice Decimal `json:"pMeDem"`
	// AskPrice is the offer price in rials.
	AskPrice Decimal `json:"pMeOf"`
	// AskOrderCount is the number of sell orders at the published level.
	AskOrderCount Count `json:"zOrdMeOf"`
	// AskQuantity is the sell quantity at the published level.
	AskQuantity Count `json:"qTitMeOf"`
	// Title is the published title (title).
	Title *string `json:"title"`
	// InsCode is the TSETMC trading-line identifier.
	InsCode *InsCode `json:"insCode"`
}

// OrderBookUpdate describes a time-stamped change to one bid and offer level.
type OrderBookUpdate struct {
	// ID is the upstream record identifier.
	ID int64 `json:"idn"`
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"dEven"`
	// Time is the exchange time of day as HHMMSS.
	Time ClockTime `json:"hEven"`
	// ReferenceID is the exchange update reference identifier.
	ReferenceID int64 `json:"refID"`
	// Level is the one-based order-book level as supplied by the exchange.
	Level int64 `json:"number"`
	// BidQuantity is the buy quantity at the published level.
	BidQuantity Count `json:"qTitMeDem"`
	// BidOrderCount is the number of buy orders at the published level.
	BidOrderCount Count `json:"zOrdMeDem"`
	// BidPrice is the bid price in rials.
	BidPrice Decimal `json:"pMeDem"`
	// AskPrice is the offer price in rials.
	AskPrice Decimal `json:"pMeOf"`
	// AskOrderCount is the number of sell orders at the published level.
	AskOrderCount Count `json:"zOrdMeOf"`
	// AskQuantity is the sell quantity at the published level.
	AskQuantity Count `json:"qTitMeOf"`
	// Title is the published title (title).
	Title *string `json:"title"`
	// InsCode is the TSETMC trading-line identifier.
	InsCode *InsCode `json:"insCode"`
}

// Trade describes a reported execution or cancellation record.
type Trade struct {
	// InsCode is the TSETMC trading-line identifier.
	InsCode *InsCode `json:"insCode"`
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"dEven"`
	// Sequence is the exchange trade sequence identifier.
	Sequence int64 `json:"nTran"`
	// Time is the exchange time of day as HHMMSS.
	Time ClockTime `json:"hEven"`
	// Quantity is the traded quantity in instrument units.
	Quantity Count `json:"qTitTran"`
	// Price is the executed price in rials.
	Price Decimal `json:"pTran"`
	// QTitNgJ is the upstream qTitNgJ value. Its meaning is unverified.
	QTitNgJ int64 `json:"qTitNgJ"`
	// ISensVarP is the provider trade indicator, including the NUL sentinel.
	ISensVarP string `json:"iSensVarP"`
	// PPhSeaCotJ is the provider per-trade pPhSeaCotJ value.
	PPhSeaCotJ Decimal `json:"pPhSeaCotJ"`
	// PPbSeaCotJ is the provider per-trade pPbSeaCotJ value.
	PPbSeaCotJ Decimal `json:"pPbSeaCotJ"`
	// IAnuTran is the provider per-trade cancellation indicator.
	IAnuTran int64 `json:"iAnuTran"`
	// XQVarPJDrPRf is the provider per-trade xqVarPJDrPRf value.
	XQVarPJDrPRf Decimal `json:"xqVarPJDrPRf"`
	// Canceled is the exchange cancellation indicator. Zero indicates an active record.
	Canceled TradeCancellation `json:"canceled"`
}

// TradeVolume describes an exchange trade volume record.
type TradeVolume struct {
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// FirstTradeTime is the first execution time in the bucket as HHMMSS.
	FirstTradeTime ClockTime `json:"firstTradeTime"`
	// LastTradeTime is the last execution time in the bucket as HHMMSS.
	LastTradeTime ClockTime `json:"lastTradeTime"`
	// Quantity is the traded quantity in instrument units.
	Quantity Count `json:"qTitTran"`
	// Price is the executed price in rials.
	Price Decimal `json:"pTran"`
}
