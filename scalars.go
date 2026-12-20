package tsetmc

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"time"
)

// InsCode is TSETMC's decimal trading-line identifier. JSON numbers and
// quoted digits decode without losing precision. It is separate from an ISIN.
type InsCode string

func (c *InsCode) UnmarshalJSON(data []byte) error {
	var text string
	if len(data) > 0 && data[0] == '"' {
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
	} else {
		text = string(data)
	}
	if !digits(text) {
		return fmt.Errorf("invalid instrument code %q", text)
	}
	*c = InsCode(text)
	return nil
}

func (c InsCode) segment() (string, error) {
	if !digits(string(c)) || strings.Trim(string(c), "0") == "" {
		return "", errors.New("instrument code must contain digits and be nonzero")
	}
	return string(c), nil
}

func digits(text string) bool {
	if text == "" {
		return false
	}
	for i := range len(text) {
		if text[i] < '0' || text[i] > '9' {
			return false
		}
	}
	return true
}

// InstrumentID is an exchange instrument identifier, such as IRO1FOLD0001.
type InstrumentID string

// ISIN is an International Securities Identification Number.
type ISIN string

// Date is a Gregorian date in YYYYMMDD form. Zero in a response means the
// upstream row did not carry its own date.
type Date int

func (d Date) segment() (string, error) {
	year, month, day := int(d)/10000, time.Month(int(d)/100%100), int(d)%100
	t := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	if year < 1000 || year > 9999 || t.Year() != year || t.Month() != month || t.Day() != day {
		return "", fmt.Errorf("invalid Gregorian date %d", d)
	}
	return strconv.Itoa(int(d)), nil
}

// ClockTime is an upstream HHMMSS time-of-day value, independent of a date.
type ClockTime int

// Flow is a TSETMC market flow code. Meaning and accepted values depend on
// the endpoint.
type Flow int

const (
	// AllFlows requests all markets on endpoints that accept flow zero.
	AllFlows Flow = 0
	// TehranFlow identifies the Tehran Stock Exchange.
	TehranFlow Flow = 1
	// FaraBourseFlow identifies Iran Fara Bourse.
	FaraBourseFlow Flow = 2
	// BaseMarketFlow identifies the Fara Bourse Base Market.
	BaseMarketFlow Flow = 4
)

func (f Flow) segment() (string, error) { return nonnegative(f).segment() }

// Count is an exact signed integer. TSETMC sometimes serializes integer
// quantities with a decimal point or exponent.
type Count int64

func (n *Count) UnmarshalJSON(data []byte) error {
	var number json.Number
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}
	s := number.String()
	if strings.ContainsAny(s, "eE") {
		r, ok := new(big.Rat).SetString(s)
		if !ok || !r.IsInt() || !r.Num().IsInt64() {
			return fmt.Errorf("invalid integer quantity %q", number)
		}
		*n = Count(r.Num().Int64())
		return nil
	}
	integer, fraction, _ := strings.Cut(s, ".")
	if strings.Trim(fraction, "0") != "" {
		return fmt.Errorf("invalid integer quantity %q", number)
	}
	i, err := strconv.ParseInt(integer, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid integer quantity %q: %w", number, err)
	}
	*n = Count(i)
	return nil
}

// Decimal stores an exact numeric token without conversion to binary
// floating point. A zero-value Decimal is unset.
type Decimal json.Number

func (n Decimal) String() string { return string(n) }

func (n *Decimal) UnmarshalJSON(data []byte) error {
	var number json.Number
	if err := json.Unmarshal(data, &number); err != nil {
		return err
	}
	if number == "" {
		return errors.New("expected a decimal number")
	}
	*n = Decimal(number)
	return nil
}

func (n Decimal) MarshalJSON() ([]byte, error) { return json.Marshal(json.Number(n)) }

type pathPart interface {
	segment() (string, error)
}

type nonnegative int64

func (n nonnegative) segment() (string, error) {
	if n < 0 {
		return "", fmt.Errorf("negative path parameter %d", n)
	}
	return strconv.FormatInt(int64(n), 10), nil
}

type textPart string

func (t textPart) segment() (string, error) {
	if t == "" || t == "." || t == ".." {
		return "", errors.New("invalid text path parameter")
	}
	return string(t), nil
}

type boolPart bool

func (b boolPart) segment() (string, error) { return strconv.FormatBool(bool(b)), nil }

// UnmarshalJSON accepts the integer and decimal-integer date encodings used
// by the daily history and chart endpoints.
func (d *Date) UnmarshalJSON(data []byte) error {
	var day Count
	if err := day.UnmarshalJSON(data); err != nil {
		return err
	}
	if day != 0 {
		if _, err := Date(day).segment(); err != nil {
			return err
		}
	}
	*d = Date(day)
	return nil
}

// Limit is the upstream top argument. Zero requests all rows where supported.
type Limit int

// SearchText is an instrument-search query in its original spelling.
type SearchText string

// Symbol is the exchange or Codal trading symbol, as published.
type Symbol string

// SectorCode is an exchange sector identifier, such as "27" for base metals.
type SectorCode string

// Resolution is a TSETMC chart interval code.
type Resolution string

// DailyResolution selects daily chart observations.
const DailyResolution Resolution = "D"

// TradeHistoryMode selects the CDN's isGrouped parameter.
type TradeHistoryMode bool

const (
	// IndividualTrades requests the ungrouped trade feed.
	IndividualTrades TradeHistoryMode = false
	// GroupedTrades requests the exchange's grouped trade feed.
	GroupedTrades TradeHistoryMode = true
)

// ClientTypeView is the first numeric mode accepted by GetClientType.
type ClientTypeView int

// ClientTypeActivity selects the investor-class activity view.
const ClientTypeActivity ClientTypeView = 1

// ClientTypeScope is the second numeric mode accepted by GetClientType.
type ClientTypeScope int

// DefaultClientTypeScope selects the exchange website's standard scope.
const DefaultClientTypeScope ClientTypeScope = 0

// TradeRanking is a provider code for a ranked trade list.
type TradeRanking string

// TopClosingPrices selects the exchange's leading closing-price changes.
const TopClosingPrices TradeRanking = "PClosingTop"

// CapitalizationRanking selects the direction of a capitalization list.
type CapitalizationRanking string

const (
	// TopCapitalizationChanges selects increases.
	TopCapitalizationChanges CapitalizationRanking = "Top"
	// BottomCapitalizationChanges selects decreases.
	BottomCapitalizationChanges CapitalizationRanking = "Btm"
)

// OrderBookRanking is a provider code for ranked order-book levels.
type OrderBookRanking string

const (
	// TopBids selects the largest published best bids.
	TopBids OrderBookRanking = "Buy"
	// TopAsks selects the largest published best offers.
	TopAsks OrderBookRanking = "Sell"
)

// PowerOrderBookRanking selects electricity bids or offers.
type PowerOrderBookRanking string

const (
	// TopPowerBids selects published electricity bids.
	TopPowerBids PowerOrderBookRanking = "EnergyPowerBuy"
	// TopPowerAsks selects published electricity offers.
	TopPowerAsks PowerOrderBookRanking = "EnergyPowerSell"
)

// PowerLoadType is the provider's electricity load category.
type PowerLoadType int

// SourceID identifies an upstream exchange data source.
type SourceID int

// SupervisionKind is the provider's supervision list category.
type SupervisionKind int

// FundKind is the provider's fund category filter.
type FundKind int

// FundRegistration identifies a fund in the exchange's fund service.
type FundRegistration int64

func (r *FundRegistration) UnmarshalJSON(data []byte) error {
	var registration Count
	if err := registration.UnmarshalJSON(data); err != nil {
		return err
	}
	*r = FundRegistration(registration)
	return nil
}

// ShareholderID identifies a published shareholder.
type ShareholderID int64

// DisclosureRowID is TSETMC's internal lookup key for disclosure attachments.
type DisclosureRowID int64

// TracingNo is a Codal disclosure tracking identifier.
type TracingNo string

// AuctionID identifies an auction in the CDN's energy service.
type AuctionID int64

// AuctionPhase selects a stage of the energy auction process.
type AuctionPhase string

const (
	// ActiveAuctions selects auctions in progress.
	ActiveAuctions AuctionPhase = "active"
	// ReadyAuctions selects upcoming auctions ready to open.
	ReadyAuctions AuctionPhase = "ready"
	// EndedAuctions selects completed auctions.
	EndedAuctions AuctionPhase = "ended"
	// SurplusAuctions selects the published surplus stage.
	SurplusAuctions AuctionPhase = "mazad"
)

// AuctionKind is the energy service's auction category.
type AuctionKind int

// AuctionSide is the provider's buy or sell side selector for an auction.
type AuctionSide string

const (
	// AuctionBuy selects bids.
	AuctionBuy AuctionSide = "A"
	// AuctionSell selects offers.
	AuctionSell AuctionSide = "V"
)

// IndexEffectDate is a Gregorian date or LatestIndexEffectDate.
type IndexEffectDate Date

// LatestIndexEffectDate requests the latest index-contribution snapshot.
const LatestIndexEffectDate IndexEffectDate = 0

func (d IndexEffectDate) segment() (string, error) {
	if d == LatestIndexEffectDate {
		return "0", nil
	}
	return Date(d).segment()
}

// ChartTimestamp is the CDN's raw chart timestamp. Its daily encoding differs
// from the Gregorian Date used by the closing-price archive.
type ChartTimestamp int64

func (t *ChartTimestamp) UnmarshalJSON(data []byte) error {
	var timestamp Count
	if err := timestamp.UnmarshalJSON(data); err != nil {
		return err
	}
	*t = ChartTimestamp(timestamp)
	return nil
}

// ReportType is the CDN's Codal report category.
type ReportType int

// ReportSubtype is the CDN's Codal report subcategory.
type ReportSubtype int

// ReportPage selects the provider's report page. Some reports use -1 for a
// document without numbered sections.
type ReportPage int

// DisclosureXML contains the document XML published inside a Codal statement.
type DisclosureXML string

// ContentTopic is a public TSETMC website content selector, such as AboutUs.
type ContentTopic string

type signedPart int

func (n signedPart) segment() (string, error) { return strconv.Itoa(int(n)), nil }

type isoDatePart Date

func (d isoDatePart) segment() (string, error) {
	s, err := Date(d).segment()
	if err != nil {
		return "", err
	}
	return s[:4] + "-" + s[4:6] + "-" + s[6:], nil
}

// ContractDate is a Gregorian YYYYMMDD date as formatted by the futures
// detail service. The service may append spaces to a date.
type ContractDate string

// TradeCancellation is the exchange's execution cancellation flag.
type TradeCancellation uint8

const (
	// TradeActive indicates an execution recorded as active.
	TradeActive TradeCancellation = 0
	// TradeCanceled indicates a canceled execution record.
	TradeCanceled TradeCancellation = 1
)
