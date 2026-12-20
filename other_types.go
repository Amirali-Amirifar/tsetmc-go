package tsetmc

// Disclosure describes an exchange disclosure record.
type Disclosure struct {
	// ID is the upstream record identifier.
	ID int64 `json:"id"`
	// Symbol is the published symbol (symbol).
	Symbol string `json:"symbol"`
	// Name is the published name (name).
	Name string `json:"name"`
	// Title is the published title (title).
	Title string `json:"title"`
	// SentDateTimeGregorian is the published sent date time gregorian (sentDateTime_Gregorian).
	SentDateTimeGregorian string `json:"sentDateTime_Gregorian"`
	// PublishDateTimeGregorian is the published publish date time gregorian (publishDateTime_Gregorian).
	PublishDateTimeGregorian string `json:"publishDateTime_Gregorian"`
	// PublishDateTimeDEven is the published publish date time deven (publishDateTime_DEven).
	PublishDateTimeDEven Date `json:"publishDateTime_DEven"`
	// MainTableRowID is the TSETMC attachment lookup row identifier.
	MainTableRowID DisclosureRowID `json:"mainTableRowID"`
	// HasHTMLReport is the published has html report (hasHtmlReport).
	HasHTMLReport int64 `json:"hasHtmlReport"`
	// HasExcelReport is the published has excel report (hasExcelReport).
	HasExcelReport int64 `json:"hasExcelReport"`
	// HasPDFReport is the published has pdfreport (hasPDFReport).
	HasPDFReport int64 `json:"hasPDFReport"`
	// HasXMLReport is the published has xmlreport (hasXMLReport).
	HasXMLReport int64 `json:"hasXMLReport"`
	// AttachmentID is the published attachment id (attachmentID).
	AttachmentID int64 `json:"attachmentID"`
	// ContentType is the published content type (contentType).
	ContentType int64 `json:"contentType"`
	// FileName is the published file name (fileName).
	FileName *string `json:"fileName"`
	// FileExtension is the published file extension (fileExtension).
	FileExtension *string `json:"fileExtension"`
	// TracingNo is the Codal disclosure tracking identifier.
	TracingNo TracingNo `json:"tracingNo"`
}

// DisclosureAttachment describes an exchange disclosure attachment record.
type DisclosureAttachment struct {
	// ID is the upstream record identifier.
	ID int64 `json:"id"`
	// FileName is the published file name (fileName).
	FileName string `json:"fileName"`
	// FileExtension is the published file extension (fileExtension).
	FileExtension string `json:"fileExtension"`
	// TracingNo is the Codal disclosure tracking identifier.
	TracingNo *TracingNo `json:"tracingNo"`
	// RowOrder is the published row order (rowOrder).
	RowOrder int64 `json:"rowOrder"`
	// FileData is the published file data (fileData).
	FileData *string `json:"fileData"`
	// MIME is the published mime (mime).
	MIME *string `json:"mime"`
}

// DisclosurePublisher describes an exchange disclosure publisher record.
type DisclosurePublisher struct {
	// ID is the upstream record identifier.
	ID int64 `json:"id"`
	// Symbol is the published symbol (symbol).
	Symbol string `json:"symbol"`
	// DisplaySymbol is the published display symbol (displaySymbol).
	DisplaySymbol string `json:"displaySymbol"`
	// Name is the published name (name).
	Name string `json:"name"`
	// ISIC is the published isic (isic).
	ISIC string `json:"isic"`
	// ReportingType is the published reporting type (reportingType).
	ReportingType string `json:"reportingType"`
	// ExecutiveManager is the published executive manager (executiveManager).
	ExecutiveManager string `json:"executiveManager"`
	// Address is the published address (address).
	Address string `json:"address"`
	// TelNumber is the published tel no (telNo).
	TelNumber string `json:"telNo"`
	// FaxNumber is the published fax no (faxNo).
	FaxNumber string `json:"faxNo"`
	// ActivitySubject is the published activity subject (activitySubject).
	ActivitySubject string `json:"activitySubject"`
	// OfficeAddress is the published office address (officeAddress).
	OfficeAddress string `json:"officeAddress"`
	// ShareOfficeAddress is the published share office address (shareOfficeAddress).
	ShareOfficeAddress string `json:"shareOfficeAddress"`
	// Website is the published website (website).
	Website string `json:"website"`
	// Email is the published email (email).
	Email string `json:"email"`
	// State is the published state (state).
	State string `json:"state"`
	// CompanyType is the published company type (companyType).
	CompanyType string `json:"companyType"`
	// StateName is the published state name (stateName).
	StateName *string `json:"stateName"`
	// Inspector is the published inspector (inspector).
	Inspector string `json:"inspector"`
	// AuditorName is the published auditor name (auditorName).
	AuditorName string `json:"auditorName"`
	// InspListedCapitalector is the published insp listed capitalector (inspListedCapitalector).
	InspListedCapitalector *string `json:"inspListedCapitalector"`
	// ListedCapital is the published listed capital (listedCapital).
	ListedCapital string `json:"listedCapital"`
	// FinancialYear is the published financial year (financialYear).
	FinancialYear string `json:"financialYear"`
	// CompanyID is the published company id (companyId).
	CompanyID *int64 `json:"companyId"`
	// FinancialManager is the published financial manager (financialManager).
	FinancialManager string `json:"financialManager"`
	// ENActivitySubject is the published en activity subject (enActivitySubject).
	ENActivitySubject *string `json:"enActivitySubject"`
	// ENAddress is the published en address (enAddress).
	ENAddress *string `json:"enAddress"`
	// ENDisplayedSymbol is the published en displayed symbol (enDisplayedSymbol).
	ENDisplayedSymbol *string `json:"enDisplayedSymbol"`
	// ENExecutiveManager is the published en executive manager (enExecutiveManager).
	ENExecutiveManager *string `json:"enExecutiveManager"`
	// ENFinancialManager is the published en financial manager (enFinancialManager).
	ENFinancialManager *string `json:"enFinancialManager"`
	// ENInspector is the published en inspector (enInspector).
	ENInspector *string `json:"enInspector"`
	// ENName is the published en name (enName).
	ENName *string `json:"enName"`
	// ENOfficeAddress is the published en office address (enOfficeAddress).
	ENOfficeAddress *string `json:"enOfficeAddress"`
	// ENShareOfficeAddress is the published en share office address (enShareOfficeAddress).
	ENShareOfficeAddress *string `json:"enShareOfficeAddress"`
	// ManagementGroup is the published management group (managementGroup).
	ManagementGroup *string `json:"managementGroup"`
	// ENManagementGroup is the published en management group (enManagementGroup).
	ENManagementGroup *string `json:"enManagementGroup"`
	// NationalCode is the published national code (nationalCode).
	NationalCode string `json:"nationalCode"`
	// CompanyType1 is the published company type1 (companyType1).
	CompanyType1 *string `json:"companyType1"`
}

// DisclosureStatement describes an exchange disclosure statement record.
type DisclosureStatement struct {
	// Title is the published title (title).
	Title string `json:"title"`
	// SentDateTimeGregorian is the published sent date time gregorian (sentDateTime_Gregorian).
	SentDateTimeGregorian string `json:"sentDateTime_Gregorian"`
	// PublishDateTimeGregorian is the published publish date time gregorian (publishDateTime_Gregorian).
	PublishDateTimeGregorian string `json:"publishDateTime_Gregorian"`
	// PublishDateTimeDEven is the published publish date time deven (publishDateTime_DEven).
	PublishDateTimeDEven Date `json:"publishDateTime_DEven"`
	// ReportSubType is the published report sub type (reportSubType).
	ReportSubType ReportSubtype `json:"reportSubType"`
	// PageID is the published page id (pageID).
	PageID ReportPage `json:"pageID"`
	// Content is the published content (content).
	Content DisclosureXML `json:"content"`
}

// EnergyAuction describes an exchange energy auction record.
type EnergyAuction struct {
	// ID is the upstream record identifier.
	ID AuctionID `json:"idn"`
	// InstrumentID is the exchange instrument identifier.
	InstrumentID int64 `json:"instrumentID"`
	// AuctionTitle is the published auction title (auctionTitle).
	AuctionTitle *string `json:"auctionTitle"`
	// AuctionDesc is the published auction desc (auctionDesc).
	AuctionDesc string `json:"auctionDesc"`
	// ProductTypeCode is the published product type code (productTypeCode).
	ProductTypeCode int64 `json:"productTypeCode"`
	// ProductsubTypeCode is the published productsub type code (productsubTypeCode).
	ProductsubTypeCode int64 `json:"productsubTypeCode"`
	// ProductDesc is the published product desc (productDesc).
	ProductDesc string `json:"productDesc"`
	// AuctionVol is the published auction vol (auctionVol).
	AuctionVol Decimal `json:"auctionVol"`
	// AuctionMaxVol is the published auction max vol (auctionMaxVol).
	AuctionMaxVol Decimal `json:"auctionMaxVol"`
	// TradeType is the published trade type (tradeType).
	TradeType string `json:"tradeType"`
	// BasePrice is the published base price (basePrice).
	BasePrice Decimal `json:"basePrice"`
	// BasePriceMin is the published base price min (basePriceMin).
	BasePriceMin Decimal `json:"basePriceMin"`
	// BasePriceMax is the published base price max (basePriceMax).
	BasePriceMax Decimal `json:"basePriceMax"`
	// AuctionDate is the published auction date (auctionDate).
	AuctionDate string `json:"auctionDate"`
	// ProducerName is the published producer name (producerName).
	ProducerName string `json:"producerName"`
	// SupplierName is the published supplier name (supplierName).
	SupplierName string `json:"supplierName"`
	// TermsOfPayment is the published terms of payment (termsOfPayment).
	TermsOfPayment string `json:"termsOfPayment"`
	// TermsOfDelivery is the published terms of delivery (termsOfDelivery).
	TermsOfDelivery string `json:"termsOfDelivery"`
	// TypeOfPackaging is the published type of packaging (typeOfPackaging).
	TypeOfPackaging *string `json:"typeOfPackaging"`
	// TargetMarket is the published target market (targetMarket).
	TargetMarket string `json:"targetMarket"`
	// AuthorizedPriceMin is the published authorized price min (authorizedPriceMin).
	AuthorizedPriceMin Decimal `json:"authorizedPriceMin"`
	// AuthorizedPriceMax is the published authorized price max (authorizedPriceMax).
	AuthorizedPriceMax Decimal `json:"authorizedPriceMax"`
	// VolUnitCode is the published vol unit code (volUnitCode).
	VolUnitCode int64 `json:"volUnitCode"`
	// VolUnitTitle is the published vol unit title (volUnitTitle).
	VolUnitTitle string `json:"volUnitTitle"`
	// MinimumPurchase is the published minimum purchase (minimumPurchase).
	MinimumPurchase int64 `json:"minimumPurchase"`
	// MinimumPurchaseForPriceDiscovery is the published minimum purchase for price discovery (minimumPurchaseForPriceDiscovery).
	MinimumPurchaseForPriceDiscovery int64 `json:"minimumPurchaseForPriceDiscovery"`
	// TickSize is the published tick size (tickSize).
	TickSize Decimal `json:"tickSize"`
	// MaximumPurchase is the published maximum purchase (maximumPurchase).
	MaximumPurchase int64 `json:"maximumPurchase"`
	// PriceUnitCode is the published price unit code (priceUnitCode).
	PriceUnitCode int64 `json:"priceUnitCode"`
	// PriceUnitTitle is the published price unit title (priceUnitTitle).
	PriceUnitTitle string `json:"priceUnitTitle"`
	// StepCode is the published step code (stepCode).
	StepCode int64 `json:"stepCode"`
	// StepTitle is the published step title (stepTitle).
	StepTitle string `json:"stepTitle"`
	// NextTransition is the published next transition (nextTransition).
	NextTransition string `json:"nextTransition"`
	// EnergySymbol is the published energy symbol (energySymbol).
	EnergySymbol string `json:"energySymbol"`
	// MaxBuyVol is the published max buy vol (maxBuyVol).
	MaxBuyVol int64 `json:"maxBuyVol"`
	// LotSize is the published lot size (lotSize).
	LotSize int64 `json:"lotSize"`
	// DivisionType is the published division type (divisionType).
	DivisionType int64 `json:"divisionType"`
	// TraderID is the published trader id (traderID).
	TraderID string `json:"traderID"`
	// PlaceOfDelivery is the published place of delivery (placeOfDelivery).
	PlaceOfDelivery string `json:"placeOfDelivery"`
	// ParallelInductorTrade is the published parallel inductor trade (parallelInductorTrade).
	ParallelInductorTrade string `json:"parallelInductorTrade"`
	// AdminDesc is the published admin desc (adminDesc).
	AdminDesc string `json:"adminDesc"`
	// CdsDesc is the published cds desc (cdsDesc).
	CdsDesc string `json:"cdsDesc"`
	// ImageData is the published image data (imageData).
	ImageData *string `json:"imageData"`
	// BoardID is the published board id (boardId).
	BoardID int64 `json:"boardId"`
	// DiscoveredPrice is the published discovered price (discoveredPrice).
	DiscoveredPrice Decimal `json:"discoveredPrice"`
	// BaseVolUnitTitle is the published base vol unit title (baseVolUnitTitle).
	BaseVolUnitTitle string `json:"baseVolUnitTitle"`
	// Quantity is the executed quantity in the specified contract unit.
	Quantity Decimal `json:"tradedQuantity"`
	// MazadTradedQuantity is the published mazad traded quantity (mazadTradedQuantity).
	MazadTradedQuantity Decimal `json:"mazadTradedQuantity"`
	// WAP is the published wap (wap).
	WAP Decimal `json:"wap"`
	// TradeTypeVal is the published trade type val (tradeTypeVal).
	TradeTypeVal *string `json:"tradeTypeVal"`
	// PackagingTitle is the published packaging title (packagingTitle).
	PackagingTitle *string `json:"packagingTitle"`
	// RemainingTime is the published remaining time (remainingTime).
	RemainingTime *string `json:"remainingTime"`
	// DeliveryPeriod is the published delivery period (deliveryPeriod).
	DeliveryPeriod *string `json:"deliveryPeriod"`
	// ClearingTitle is the published clearing title (clearingTitle).
	ClearingTitle *string `json:"clearingTitle"`
	// BrokerName is the published broker name (brokerName).
	BrokerName *string `json:"brokerName"`
	// DestinationName is the published destination name (destinationName).
	DestinationName *string `json:"destinationName"`
}

// EnergyAuctionOverview describes an exchange energy auction overview record.
type EnergyAuctionOverview struct {
	// TotalCount is the published total count (totalCount).
	TotalCount int64 `json:"totalCount"`
	// TotalValue is the published total value (totalValue).
	TotalValue Decimal `json:"totalValue"`
	// MazadCount is the published mazad count (mazadCount).
	MazadCount int64 `json:"mazadCount"`
	// MazadValue is the published mazad value (mazadValue).
	MazadValue Decimal `json:"mazadValue"`
}

// EnergyOrder describes an exchange energy order record.
type EnergyOrder struct {
	// OrderCount is the number of orders aggregated at this price level.
	OrderCount int64 `json:"orderCount"`
	// OrderPrice is the price of orders aggregated at this level, in the auction price unit.
	OrderPrice Decimal `json:"orderPrice"`
	// OrderQuantity is the total quantity of orders at this level, in the auction volume unit.
	OrderQuantity Decimal `json:"orderQuantity"`
}

// EnergyTrade describes an exchange energy trade record.
type EnergyTrade struct {
	// TradeDate is the published trade date (tradeDate).
	TradeDate string `json:"tradeDate"`
	// Price is the published execution price in the specified price unit.
	Price Decimal `json:"tradedPrice"`
	// Quantity is the executed quantity in the specified contract unit.
	Quantity Decimal `json:"tradedQuantity"`
}

// Future describes an exchange future record.
type Future struct {
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// Symbol is the trading symbol as published by TSETMC.
	Symbol Symbol `json:"lVal18AFC"`
	// Name is the instrument or issuer display name.
	Name string `json:"lVal30"`
	// TradeCount is the published trade count.
	TradeCount Count `json:"zTotTran"`
	// Volume is the volume traded in instrument units.
	Volume Count `json:"qTotTran5J"`
	// Value is the traded value in Iranian rials.
	Value Decimal `json:"qTotCap"`
	// Close is the official closing or current calculated closing price in rials.
	Close Decimal `json:"pClosing"`
	// PreviousPrice is the prior session's exchange reference price in rials.
	PreviousPrice Decimal `json:"priceYesterday"`
	// OpenInterest is the open position count reported by the provider.
	OpenInterest int64 `json:"mop"`
	// YesterdayMOP is the published yesterday mop (yesterdayMOP).
	YesterdayMOP int64 `json:"yesterdayMOP"`
	// LastPrice is the price of the last trade in rials.
	LastPrice Decimal `json:"pDrCotVal"`
	// UnderlyingName is the display name of the underlying instrument.
	UnderlyingName string `json:"lVal30_UA"`
	// PClosingUA is the published p closing ua (pClosing_UA).
	PClosingUA int64 `json:"pClosing_UA"`
	// PriceYesterdayUA is the published price yesterday ua (priceYesterday_UA).
	PriceYesterdayUA int64 `json:"priceYesterday_UA"`
	// PDrCotValUA is the published p dr cot val ua (pDrCotVal_UA).
	PDrCotValUA int64 `json:"pDrCotVal_UA"`
	// BeginDate is the published begin date (beginDate).
	BeginDate string `json:"beginDate"`
	// EndDate is the published end date (endDate).
	EndDate string `json:"endDate"`
	// DaysRemaining is the provider-reported days remaining to expiry.
	DaysRemaining int64 `json:"remainedDay"`
	// ContractSize is the published contract size (contractSize).
	ContractSize int64 `json:"contractSize"`
	// UnderlyingInsCode is the TSETMC trading-line code of the underlying.
	UnderlyingInsCode InsCode `json:"uaInsCode"`
	// BidQuantity is the buy quantity at the published level.
	BidQuantity Count `json:"qTitMeDem"`
	// AskQuantity is the sell quantity at the published level.
	AskQuantity Count `json:"qTitMeOf"`
	// BidPrice is the bid price in rials.
	BidPrice Decimal `json:"pMeDem"`
	// AskPrice is the offer price in rials.
	AskPrice Decimal `json:"pMeOf"`
	// InstrumentGroup is the published instrument group (instrumentGroup).
	InstrumentGroup string `json:"instrumentGroup"`
}

// FutureContract describes an exchange future contract record.
type FutureContract struct {
	// ID is the upstream record identifier.
	ID int64 `json:"id"`
	// ISIN is the futures contract ISIN.
	ISIN ISIN `json:"cisin"`
	// BaseInstrumentCIsin is the published base instrument cisin (baseInstrumentCIsin).
	BaseInstrumentCIsin ISIN `json:"baseInstrumentCIsin"`
	// Quantity is the published quantity (quantity).
	Quantity int64 `json:"quantity"`
	// MaxClientOP is the published max client op (maxClientOP).
	MaxClientOP Count `json:"maxClientOP"`
	// MaxActClientOP is the published max act client op (maxActClientOP).
	MaxActClientOP Count `json:"maxActClientOP"`
	// MaxBrokerOP is the published max broker op (maxBrokerOP).
	MaxBrokerOP Count `json:"maxBrokerOP"`
	// MaxMarketOP is the published max market op (maxMarketOP).
	MaxMarketOP Count `json:"maxMarketOP"`
	// BeginDate is the published begin date (beginDate).
	BeginDate ContractDate `json:"beginDate"`
	// EndDate is the published end date (endDate).
	EndDate ContractDate `json:"endDate"`
	// PhysicalSettlementDate is the published physical settlement date (physicalSettlementDate).
	PhysicalSettlementDate ContractDate `json:"physicalSettlementDate"`
	// PrioritizationstlmntDate is the published prioritizationstlmnt date (prioritizationstlmntDate).
	PrioritizationstlmntDate ContractDate `json:"prioritizationstlmntDate"`
	// CashStlmntDate is the published cash stlmnt date (cashStlmntDate).
	CashStlmntDate ContractDate `json:"cashStlmntDate"`
	// ImaValue is the published ima value (imaValue).
	ImaValue Decimal `json:"imaValue"`
	// RmbValue is the published rmb value (rmbValue).
	RmbValue Decimal `json:"rmbValue"`
	// CRoundValue is the published c round value (cRound_Value).
	CRoundValue int64 `json:"cRound_Value"`
	// DExtraMargin is the published d extra margin (dExtraMargin).
	DExtraMargin int64 `json:"dExtraMargin"`
	// MaintananceMarginPercent is the published maintanance margin percent (maintananceMarginPercent).
	MaintananceMarginPercent Decimal `json:"maintananceMarginPercent"`
	// PartialStlmntIsAllowded is the published partial stlmnt is allowded (partialStlmntIsAllowded).
	PartialStlmntIsAllowded bool `json:"partialStlmntIsAllowded"`
	// Month is the published month (month).
	Month int64 `json:"month"`
	// Year is the published year (year).
	Year int64 `json:"year"`
	// SettlementTypeID is the published settlement type id (settlementTypeID).
	SettlementTypeID int64 `json:"settlementTypeID"`
	// SettlementTypeName is the published settlement type name (settlementTypeName).
	SettlementTypeName string `json:"settlementTypeName"`
	// AppropiationID is the published appropiation id (appropiationID).
	AppropiationID int64 `json:"appropiationID"`
	// AppropriationName is the published appropriation name (appropriationName).
	AppropriationName string `json:"appropriationName"`
	// BaseAssetPriceDeterminationID is the published base asset price determination id (baseAssetPriceDeterminationID).
	BaseAssetPriceDeterminationID int64 `json:"baseAssetPriceDeterminationID"`
	// PenaltyRatio is the published penalty ratio (penaltyRatio).
	PenaltyRatio Decimal `json:"penaltyRatio"`
	// BaseAssetPriceName is the published base asset price name (baseAssetPriceName).
	BaseAssetPriceName string `json:"baseAssetPriceName"`
	// PhysicalFeeRatio is the published physical fee ratio (physicalFeeRatio).
	PhysicalFeeRatio Decimal `json:"physicalFeeRatio"`
	// CashFeeRatio is the published cash fee ratio (cashFeeRatio).
	CashFeeRatio Decimal `json:"cashFeeRatio"`
	// TaxRatio is the published tax ratio (taxRatio).
	TaxRatio Decimal `json:"taxRatio"`
	// UnderlyingInsCode is the trading-line identifier of the underlying instrument.
	UnderlyingInsCode InsCode `json:"insCode"`
	// OpenInterest is the open position count reported by the provider.
	OpenInterest int64 `json:"mop"`
	// BaseInstrumentLVal18AFC is the published base instrument lval18 afc (baseInstrumentLVal18AFC).
	BaseInstrumentLVal18AFC string `json:"baseInstrumentLVal18AFC"`
}

// LearningFile describes an exchange learning file record.
type LearningFile struct {
	// LearningFileID is the published learning file id (learningFileID).
	LearningFileID int64 `json:"learningFileID"`
	// ParentID is the published parent id (parentID).
	ParentID int64 `json:"parentID"`
	// Type is the published type (type).
	Type int64 `json:"type"`
	// FileName is the published file name (fileName).
	FileName string `json:"fileName"`
	// Path is the published path (path).
	Path string `json:"path"`
}

// LearningTopic describes an exchange learning topic record.
type LearningTopic struct {
	// LearningFiles is the published learning files (learningFiles).
	LearningFiles []LearningFile `json:"learningFiles"`
	// LearningTopicID is the published learning topic id (learningTopicID).
	LearningTopicID int64 `json:"learningTopicID"`
	// Type is the published type (type).
	Type int64 `json:"type"`
	// Title is the published title (title).
	Title string `json:"title"`
	// SubTitle is the published sub title (subTitle).
	SubTitle string `json:"subTitle"`
	// CreationDate is the published creation date (creationDate).
	CreationDate string `json:"creationDate"`
}

// OptionContract describes an exchange option contract record.
type OptionContract struct {
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// InstrumentID is the exchange instrument identifier.
	InstrumentID InstrumentID `json:"instrumentID"`
	// BuyOP is the published buy op (buyOP).
	BuyOP int64 `json:"buyOP"`
	// SellOP is the published sell op (sellOP).
	SellOP int64 `json:"sellOP"`
	// ContractSize is the published contract size (contractSize).
	ContractSize int64 `json:"contractSize"`
	// StrikePrice is the published strike price (strikePrice).
	StrikePrice Decimal `json:"strikePrice"`
	// UnderlyingInsCode is the TSETMC trading-line code of the underlying.
	UnderlyingInsCode InsCode `json:"uaInsCode"`
	// BeginDate is the published begin date (beginDate).
	BeginDate Date `json:"beginDate"`
	// EndDate is the published end date (endDate).
	EndDate Date `json:"endDate"`
	// AFactor is the published a factor (aFactor).
	AFactor Decimal `json:"aFactor"`
	// BFactor is the published b factor (bFactor).
	BFactor Decimal `json:"bFactor"`
	// CFactor is the published c factor (cFactor).
	CFactor Decimal `json:"cFactor"`
	// Delta is the published delta (delta).
	Delta Decimal `json:"delta"`
	// MarketSameRiskOP is the published market same risk op (marketSameRiskOP).
	MarketSameRiskOP int64 `json:"marketSameRiskOP"`
}

// OptionPair describes a matched call and put with the same strike and expiry.
type OptionPair struct {
	// PutInsCode is the TSETMC trading-line identifier of the put contract.
	PutInsCode string `json:"insCode_P"`
	// CallInsCode is the TSETMC trading-line identifier of the call contract.
	CallInsCode string `json:"insCode_C"`
	// ContractSize is the published contract size (contractSize).
	ContractSize int64 `json:"contractSize"`
	// UnderlyingInsCode is the TSETMC trading-line code of the underlying.
	UnderlyingInsCode InsCode `json:"uaInsCode"`
	// PutSymbol is the trading symbol as published by TSETMC.
	PutSymbol string `json:"lVal18AFC_P"`
	// PutName is the instrument or issuer display name.
	PutName string `json:"lVal30_P"`
	// PutTradeCount is the published trade count.
	PutTradeCount int64 `json:"zTotTran_P"`
	// PutVolume is the volume traded in instrument units.
	PutVolume int64 `json:"qTotTran5J_P"`
	// PutValue is the traded value in Iranian rials.
	PutValue Decimal `json:"qTotCap_P"`
	// NotionalValueP is the published notional value p (notionalValue_P).
	NotionalValueP Decimal `json:"notionalValue_P"`
	// PutClose is the official closing or current calculated closing price in rials for the put contract.
	PutClose int64 `json:"pClosing_P"`
	// PutPreviousPrice is the prior session's exchange reference price in rials for the put contract.
	PutPreviousPrice int64 `json:"priceYesterday_P"`
	// MarketSameRiskOPP is the published market same risk op p (marketSameRiskOP_P).
	MarketSameRiskOPP int64 `json:"marketSameRiskOP_P"`
	// OPP is the published o p p (oP_P).
	OPP int64 `json:"oP_P"`
	// PutLastPrice is the price of the last trade in rials for the put contract.
	PutLastPrice int64 `json:"pDrCotVal_P"`
	// UnderlyingName is the display name of the underlying instrument.
	UnderlyingName string `json:"lval30_UA"`
	// PClosingUA is the published p closing ua (pClosing_UA).
	PClosingUA int64 `json:"pClosing_UA"`
	// PDrCotValUA is the published p dr cot val ua (pDrCotVal_UA).
	PDrCotValUA int64 `json:"pDrCotVal_UA"`
	// PriceYesterdayUA is the published price yesterday ua (priceYesterday_UA).
	PriceYesterdayUA int64 `json:"priceYesterday_UA"`
	// BeginDate is the published begin date (beginDate).
	BeginDate string `json:"beginDate"`
	// EndDate is the published end date (endDate).
	EndDate string `json:"endDate"`
	// StrikePrice is the published strike price (strikePrice).
	StrikePrice Decimal `json:"strikePrice"`
	// DaysRemaining is the provider-reported days remaining to expiry.
	DaysRemaining int64 `json:"remainedDay"`
	// CallLastPrice is the price of the last trade in rials for the call contract.
	CallLastPrice int64 `json:"pDrCotVal_C"`
	// OPC is the published o p c (oP_C).
	OPC int64 `json:"oP_C"`
	// CallClose is the official closing or current calculated closing price in rials for the call contract.
	CallClose int64 `json:"pClosing_C"`
	// CallPreviousPrice is the prior session's exchange reference price in rials for the call contract.
	CallPreviousPrice int64 `json:"priceYesterday_C"`
	// MarketSameRiskOPC is the published market same risk op c (marketSameRiskOP_C).
	MarketSameRiskOPC int64 `json:"marketSameRiskOP_C"`
	// NotionalValueC is the published notional value c (notionalValue_C).
	NotionalValueC Decimal `json:"notionalValue_C"`
	// CallValue is the traded value in Iranian rials.
	CallValue Decimal `json:"qTotCap_C"`
	// CallVolume is the volume traded in instrument units.
	CallVolume int64 `json:"qTotTran5J_C"`
	// CallTradeCount is the published trade count.
	CallTradeCount int64 `json:"zTotTran_C"`
	// CallName is the instrument or issuer display name.
	CallName string `json:"lVal30_C"`
	// CallSymbol is the trading symbol as published by TSETMC.
	CallSymbol string `json:"lVal18AFC_C"`
	// PutBidPrice is the bid price in rials for the put contract.
	PutBidPrice int64 `json:"pMeDem_P"`
	// PutBidQuantity is the buy quantity at the published level.
	PutBidQuantity int64 `json:"qTitMeDem_P"`
	// PutAskPrice is the offer price in rials for the put contract.
	PutAskPrice int64 `json:"pMeOf_P"`
	// PutAskQuantity is the sell quantity at the published level.
	PutAskQuantity int64 `json:"qTitMeOf_P"`
	// CallBidPrice is the bid price in rials for the call contract.
	CallBidPrice int64 `json:"pMeDem_C"`
	// CallBidQuantity is the buy quantity at the published level.
	CallBidQuantity int64 `json:"qTitMeDem_C"`
	// CallAskPrice is the offer price in rials for the call contract.
	CallAskPrice int64 `json:"pMeOf_C"`
	// CallAskQuantity is the sell quantity at the published level.
	CallAskQuantity int64 `json:"qTitMeOf_C"`
	// YesterdayOPC is the published yesterday op c (yesterdayOP_C).
	YesterdayOPC int64 `json:"yesterdayOP_C"`
	// YesterdayOPP is the published yesterday op p (yesterdayOP_P).
	YesterdayOPP int64 `json:"yesterdayOP_P"`
}

// PowerOverview describes an exchange power overview record.
type PowerOverview struct {
	// TotalCount is the published total count (totalCount).
	TotalCount int64 `json:"totalCount"`
	// TotalValue is the published total value (totalValue).
	TotalValue Decimal `json:"totalValue"`
	// MazadCount is the published mazad count (mazadCount).
	MazadCount int64 `json:"mazadCount"`
	// MazadValue is the published mazad value (mazadValue).
	MazadValue Decimal `json:"mazadValue"`
	// DPEPlus64MarketActivityQTotCap is the published dpe plus64 market activity qtot cap (dpePlus64_MarketActivityQTotCap).
	DPEPlus64MarketActivityQTotCap Decimal `json:"dpePlus64_MarketActivityQTotCap"`
	// F64MarketActivityQTotCap is the published f64 market activity qtot cap (f64_MarketActivityQTotCap).
	F64MarketActivityQTotCap Decimal `json:"f64_MarketActivityQTotCap"`
	// F69MarketActivityQTotCap is the published f69 market activity qtot cap (f69_MarketActivityQTotCap).
	F69MarketActivityQTotCap Decimal `json:"f69_MarketActivityQTotCap"`
	// DGEPlus69MarketActivityQTotCap is the published dge plus69 market activity qtot cap (dgePlus69_MarketActivityQTotCap).
	DGEPlus69MarketActivityQTotCap Decimal `json:"dgePlus69_MarketActivityQTotCap"`
	// F60MarketActivityQTotCap is the published f60 market activity qtot cap (f60_MarketActivityQTotCap).
	F60MarketActivityQTotCap Decimal `json:"f60_MarketActivityQTotCap"`
	// DggPlus60MarketActivityQTotCap is the published dgg plus60 market activity qtot cap (dggPlus60_MarketActivityQTotCap).
	DggPlus60MarketActivityQTotCap Decimal `json:"dggPlus60_MarketActivityQTotCap"`
	// F69MarketActivityZTotTran is the published f69 market activity ztot tran (f69_MarketActivityZTotTran).
	F69MarketActivityZTotTran Decimal `json:"f69_MarketActivityZTotTran"`
	// F60MarketActivityZTotTran is the published f60 market activity ztot tran (f60_MarketActivityZTotTran).
	F60MarketActivityZTotTran Decimal `json:"f60_MarketActivityZTotTran"`
	// F64MarketActivityZTotTran is the published f64 market activity ztot tran (f64_MarketActivityZTotTran).
	F64MarketActivityZTotTran Decimal `json:"f64_MarketActivityZTotTran"`
	// MarketStateTitle is the published market state title (marketStateTitle).
	MarketStateTitle string `json:"marketStateTitle"`
}

// RankedOrderBookLevel describes an exchange ranked order book level record.
type RankedOrderBookLevel struct {
	// InsCode is the TSETMC trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// Instrument is the published instrument (instrument).
	Instrument *InstrumentReference `json:"instrument"`
	// PowerInstrumentDate is the published power instrument date (powerInstrumentDate).
	PowerInstrumentDate *string `json:"powerInstrumentDate"`
	// Val is the published val (val).
	Val Decimal `json:"val"`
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
}

// StaticContent describes an exchange static content record.
type StaticContent struct {
	// ID is the upstream record identifier.
	ID int64 `json:"id"`
	// Code is the published code (code).
	Code string `json:"code"`
	// Title is the published title (title).
	Title string `json:"title"`
	// Content is the published content (content).
	Content string `json:"content"`
	// Priority is the published priority (priority).
	Priority int64 `json:"priority"`
}
