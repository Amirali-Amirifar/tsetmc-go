package tsetmc

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
)

// MarketMapSelection is the exchange's hyphen-delimited market selection.
type MarketMapSelection string

// StockMarketMap selects stocks on the Tehran Stock Exchange and Iran Fara Bourse.
const StockMarketMap MarketMapSelection = "TseStock-OtcStock-"

// MarketMapMetric selects the size metric used by the exchange visualization.
type MarketMapMetric int

// DefaultMarketMapMetric is the exchange website's initial selection.
const DefaultMarketMapMetric MarketMapMetric = 1

// MarketMapOptions configures the public market-map data request.
type MarketMapOptions struct {
	// Markets selects the market segments. An empty value selects the stock map.
	Markets MarketMapSelection
	// Width is the requested visualization width in pixels. Zero uses 1920.
	Width int
	// Sector restricts results to an exchange sector. The default is all sectors.
	Sector SectorCode
	// Metric selects the map size metric. Zero uses the website's default metric.
	Metric MarketMapMetric
	// SinceTime is the last observed exchange time as HHMMSS. Zero requests a full snapshot.
	SinceTime ClockTime
}

// MarketMapEntry is a security and its visualization data from the market map.
type MarketMapEntry struct {
	// InsCode is the exchange's trading-line identifier.
	InsCode InsCode `json:"insCode"`
	// Date is the exchange session date.
	Date Date `json:"dEven"`
	// Time is the update time as HHMMSS.
	Time ClockTime `json:"hEven"`
	// Close is the official closing price in rials.
	Close Decimal `json:"pClosing"`
	// LastPrice is the last traded price in rials.
	LastPrice Decimal `json:"pDrCotVal"`
	// TradeCount is the number of trades.
	TradeCount Count `json:"zTotTran"`
	// Volume is the number of traded units.
	Volume Count `json:"qTotTran5J"`
	// Value is the traded value in rials.
	Value Decimal `json:"qTotCap"`
	// PreviousPrice is the exchange's previous reference price in rials.
	PreviousPrice Decimal `json:"priceYesterday"`
	// Symbol is the exchange trading symbol.
	Symbol Symbol `json:"lVal18AFC"`
	// Name is the display name of the instrument.
	Name string `json:"lVal30"`
	// SectorName is the exchange's sector label.
	SectorName string `json:"lSecVal"`
	// MarketCap is the market capitalization reported by the provider in rials.
	MarketCap Decimal `json:"marketCap"`
	// LastPriceChangePercent is the provider's last-trade change percentage.
	LastPriceChangePercent Decimal `json:"percent"`
	// ClosingPriceChangePercent is the provider's closing-price change percentage.
	ClosingPriceChangePercent Decimal `json:"priceChangePercent"`
	// DisplayTime is the time label formatted by the exchange.
	DisplayTime string `json:"hEvenShow"`
	// Color is the exchange's tile color.
	Color string `json:"color"`
	// FontSize is the exchange's label font size.
	FontSize int64 `json:"fontSize"`
	// FontColor is the exchange's label color.
	FontColor string `json:"fontColor"`
	// Label is the exchange's tile label.
	Label string `json:"customLabel"`
}

// MarketMap returns the security rows used in the CDN market map.
func (c *Client) MarketMap(ctx context.Context, options MarketMapOptions) ([]MarketMapEntry, error) {
	if options.Markets == "" {
		options.Markets = StockMarketMap
	}
	if options.Width == 0 {
		options.Width = 1920
	}
	if options.Sector == "" {
		options.Sector = "0"
	}
	if options.Metric == 0 {
		options.Metric = DefaultMarketMapMetric
	}
	query := "market=" + url.QueryEscape(string(options.Markets)) +
		"&size=" + strconv.Itoa(options.Width) +
		"&sector=" + url.QueryEscape(string(options.Sector)) +
		"&typeSelected=" + strconv.Itoa(int(options.Metric)) +
		"&hEven=" + strconv.Itoa(int(options.SinceTime))

	var entries []MarketMapEntry
	err := c.getJSON(ctx, "ClosingPrice/GetMarketMap", query, func(decoder *json.Decoder) error {
		if err := decoder.Decode(&entries); err != nil {
			return err
		}
		return required(entries != nil, "market map array")
	})
	if err != nil {
		return nil, err
	}
	return entries, nil
}
