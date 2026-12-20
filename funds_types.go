package tsetmc

// ETFObservation describes an exchange etf observation record.
type ETFObservation struct {
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"deven"`
	// Time is the exchange time of day as HHMMSS.
	Time ClockTime `json:"hEven"`
	// RedemptionNAV is the published redemption net asset value in rials.
	RedemptionNAV Decimal `json:"pRedTran"`
	// SubscriptionNAV is the published subscription net asset value in rials.
	SubscriptionNAV Decimal `json:"pSubTran"`
	// IClose is the upstream iClose status flag.
	IClose int64 `json:"iClose"`
}

// Fund describes an exchange fund record.
type Fund struct {
	// Stats is the published stats (stats).
	Stats []FundStat `json:"stats"`
	// Registration is the fund registration number.
	Registration FundRegistration `json:"regNo"`
	// FundType is the published fund type (fundType).
	FundType int64 `json:"fundType"`
	// FundSize is the published fund size (fundSize).
	FundSize int64 `json:"fundSize"`
	// RecordDate is the published record date (recordDate).
	RecordDate string `json:"recordDate"`
	// RedemptionNAV is the net asset value per unit on redemption in rials.
	RedemptionNAV Decimal `json:"navRed"`
	// SubscriptionNAV is the net asset value per unit on subscription in rials.
	SubscriptionNAV Decimal `json:"navSub"`
	// StatisticalNAV is the published statistical net asset value per unit in rials.
	StatisticalNAV Decimal `json:"navStat"`
	// InitiationDate is the published initiation date (initiationDate).
	InitiationDate string `json:"initiationDate"`
	// NetAssets is the net assets in Iranian rials.
	NetAssets Decimal `json:"netAsset"`
	// Units is the published units (units).
	Units Decimal `json:"units"`
	// UnitsSub is the published units sub (unitsSub).
	UnitsSub Decimal `json:"unitsSub"`
	// UnitsRed is the published units red (unitsRed).
	UnitsRed Decimal `json:"unitsRed"`
	// PortfolioFiveBest is the published portfolio five best (portfolioFiveBest).
	PortfolioFiveBest Decimal `json:"portfolioFiveBest"`
	// PortfolioStock is the published portfolio stock (portfolioStock).
	PortfolioStock Decimal `json:"portfolioStock"`
	// PortfolioBond is the published portfolio bond (portfolioBond).
	PortfolioBond Decimal `json:"portfolioBond"`
	// PortfolioDeposit is the published portfolio deposit (portfolioDeposit).
	PortfolioDeposit Decimal `json:"portfolioDeposit"`
	// PortfolioOther is the published portfolio other (portfolioOther).
	PortfolioOther Decimal `json:"portfolioOther"`
	// PortfolioCash is the published portfolio cash (portfolioCash).
	PortfolioCash Decimal `json:"portfolioCash"`
	// Custodian is the published custodian (custodian).
	Custodian string `json:"custodian"`
	// CustodianEN is the published custodian en (custodianEN).
	CustodianEN *string `json:"custodianEN"`
	// Guarantor is the published guarantor (guarantor).
	Guarantor string `json:"guarantor"`
	// GuarantorEN is the published guarantor en (guarantorEN).
	GuarantorEN *string `json:"guarantorEN"`
	// Manager is the published manager (manager).
	Manager string `json:"manager"`
	// ManagerEN is the published manager en (managerEN).
	ManagerEN *string `json:"managerEN"`
	// InvestmentManager is the published investment manager (investmentManager).
	InvestmentManager string `json:"investmentManager"`
	// InvestmentManagerEN is the published investment manager en (investmentManagerEN).
	InvestmentManagerEN *string `json:"investmentManagerEN"`
	// MarketMaker is the published market maker (marketMaker).
	MarketMaker *string `json:"marketMaker"`
	// MarketMakerEN is the published market maker en (marketMakerEN).
	MarketMakerEN *string `json:"marketMakerEN"`
	// Auditor is the published auditor (auditor).
	Auditor *string `json:"auditor"`
	// AuditorEN is the published auditor en (auditorEN).
	AuditorEN *string `json:"auditorEN"`
	// Name is the published name (name).
	Name *string `json:"name"`
	// NameEN is the published name en (nameEN).
	NameEN *string `json:"nameEN"`
	// WebSite is the published web site (webSite).
	WebSite string `json:"webSite"`
	// WebSiteEN is the published web site en (webSiteEN).
	WebSiteEN *string `json:"webSiteEN"`
	// RetInvNumber is the published ret inv no (retInvNo).
	RetInvNumber int64 `json:"retInvNo"`
	// InsInvNumber is the published ins inv no (insInvNo).
	InsInvNumber int64 `json:"insInvNo"`
	// RetInvPercent is the published ret inv percent (retInvPercent).
	RetInvPercent Decimal `json:"retInvPercent"`
	// InsInvPercent is the published ins inv percent (insInvPercent).
	InsInvPercent Decimal `json:"insInvPercent"`
	// NaturalPercent is the published natural percent (naturalPercent).
	NaturalPercent Decimal `json:"naturalPercent"`
	// LegalPercent is the published legal percent (legalPercent).
	LegalPercent Decimal `json:"legalPercent"`
	// GuaranteedEarningRate is the published guaranteed earning rate (guaranteedEarningRate).
	GuaranteedEarningRate Decimal `json:"guaranteedEarningRate"`
	// EstimatedEarningRate is the published estimated earning rate (estimatedEarningRate).
	EstimatedEarningRate Decimal `json:"estimatedEarningRate"`
	// DividentIntervalPeriod is the published divident interval period (dividentIntervalPeriod).
	DividentIntervalPeriod int64 `json:"dividentIntervalPeriod"`
	// Day1Return is the published day1 return (day1Return).
	Day1Return Decimal `json:"day1Return"`
	// Day7Return is the published day7 return (day7Return).
	Day7Return Decimal `json:"day7Return"`
	// Day30Return is the published day30 return (day30Return).
	Day30Return Decimal `json:"day30Return"`
	// Day90Return is the published day90 return (day90Return).
	Day90Return Decimal `json:"day90Return"`
	// Day180Return is the published day180 return (day180Return).
	Day180Return Decimal `json:"day180Return"`
	// Day365Return is the published day365 return (day365Return).
	Day365Return Decimal `json:"day365Return"`
	// DayFirstReturn is the published day first return (dayFirstReturn).
	DayFirstReturn Decimal `json:"dayFirstReturn"`
	// MfName is the published mf name (mfName).
	MfName string `json:"mfName"`
	// FixIncome is the published fix income (fixIncome).
	FixIncome int64 `json:"fixIncome"`
	// MfNameEng is the published mf name eng (mfNameEng).
	MfNameEng string `json:"mfNameEng"`
}

// FundStat describes an exchange fund stat record.
type FundStat struct {
	// RecordDate is the published record date (recordDate).
	RecordDate string `json:"recordDate"`
	// SubscriptionNAV is the net asset value per unit on subscription in rials.
	SubscriptionNAV Decimal `json:"navSub"`
	// NetAssets is the net assets in Iranian rials.
	NetAssets Decimal `json:"netAsset"`
	// StatisticalNAV is the published statistical net asset value per unit in rials.
	StatisticalNAV Decimal `json:"navStat"`
	// RedemptionNAV is the net asset value per unit on redemption in rials.
	RedemptionNAV Decimal `json:"navRed"`
}

// HoldingChange describes an exchange holding change record.
type HoldingChange struct {
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// Name is the published name (name).
	Name string `json:"name"`
	// FirstDay is the published first day (firstDay).
	FirstDay Decimal `json:"firstDay"`
	// SecondDay is the published second day (secondDay).
	SecondDay Decimal `json:"secondDay"`
	// ThirdDay is the published third day (thirdDay).
	ThirdDay Decimal `json:"thirdDay"`
	// FourthDay is the published fourth day (fourthDay).
	FourthDay Decimal `json:"fourthDay"`
	// FifthDay is the published fifth day (fifthDay).
	FifthDay Decimal `json:"fifthDay"`
}

// PortfolioHolding describes an exchange portfolio holding record.
type PortfolioHolding struct {
	// Instrument is the published instrument (instrument).
	Instrument *InstrumentReference `json:"instrument"`
	// Shares is the reported shares held.
	Shares Count `json:"numberOfShares"`
	// OwnershipPercent is the reported percentage of outstanding shares.
	OwnershipPercent Decimal `json:"perOfShares"`
}

// ShareholderMovement describes an exchange shareholder movement record.
type ShareholderMovement struct {
	// Name is the published name (name).
	Name string `json:"name"`
	// InsList is the published ins list (insList).
	InsList []HoldingChange `json:"insList"`
}

// ShareholderPosition describes an exchange shareholder position record.
type ShareholderPosition struct {
	// HolderID is the shareholder identifier in TSETMC.
	HolderID ShareholderID `json:"shareHolderID"`
	// HolderName is the published shareholder name.
	HolderName *string `json:"shareHolderName"`
	// ISIN is the security ISIN, when supplied.
	ISIN ISIN `json:"cIsin"`
	// Date is the Gregorian observation date as YYYYMMDD.
	Date Date `json:"dEven"`
	// Shares is the reported shares held.
	Shares Count `json:"numberOfShares"`
	// OwnershipPercent is the reported percentage of outstanding shares.
	OwnershipPercent Decimal `json:"perOfShares"`
	// Change is the published change (change).
	Change int64 `json:"change"`
	// ChangeAmount is the published change amount (changeAmount).
	ChangeAmount Decimal `json:"changeAmount"`
	// PositionID is the upstream instrument-specific holding identifier.
	PositionID int64 `json:"shareHolderShareID"`
}
