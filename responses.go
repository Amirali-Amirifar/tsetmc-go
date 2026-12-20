package tsetmc

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// RelatedQuotes holds quotes and recent prices for instruments in an index or sector.
type RelatedQuotes struct {
	// Quotes contains the instruments returned for the requested group.
	Quotes []Quote
	// RecentPrices contains the accompanying thirty-day price observations.
	RecentPrices []ClosingSnapshot
}

// ShareholderChanges holds the rolling major-shareholder report.
type ShareholderChanges struct {
	// Holders contains positions grouped by published shareholder name.
	Holders []ShareholderMovement `json:"shareHoldersChanges"`
	// Dates contains the published report dates in display order.
	Dates []Date `json:"dates"`
}

// PaperType is a market-watch security type filter.
type PaperType int

// MarketWatchOptions describes the filters sent to the exchange's market board.
type MarketWatchOptions struct {
	// Flow limits the results to an exchange market. Zero selects all markets.
	Flow Flow
	// Sector limits the results to the given sector. An empty value selects all sectors.
	Sector SectorCode
	// PaperTypes limits the results to the supplied instrument categories.
	PaperTypes []PaperType
	// ShowTraded limits results to instruments with trades.
	ShowTraded bool
	// WithBestLimits includes the published bid and offer levels.
	WithBestLimits bool
	// SinceTime is the market-watch update cursor in HHMMSS form.
	SinceTime ClockTime
	// SinceReference is the market-watch update reference cursor.
	SinceReference int64
}

func (o MarketWatchOptions) query() string {
	q := "market=" + strconv.Itoa(int(o.Flow)) +
		"&industrialGroup=" + url.QueryEscape(string(o.Sector)) +
		"&showTraded=" + strconv.FormatBool(o.ShowTraded) +
		"&withBestLimits=" + strconv.FormatBool(o.WithBestLimits) +
		"&hEven=" + strconv.Itoa(int(o.SinceTime)) +
		"&RefID=" + strconv.FormatInt(o.SinceReference, 10)
	for _, paper := range o.PaperTypes {
		q += "&paperTypes%5B%5D=" + strconv.Itoa(int(paper))
	}
	return q
}

// MarketPriceBatchRow is a price observation from the CDN's bulk archive.
type MarketPriceBatchRow struct {
	// Offset is the provider's batch offset.
	Offset int64 `json:"offset"`
	// Low is the lowest traded price in rials.
	Low Decimal `json:"priceMin"`
	// High is the highest traded price in rials.
	High Decimal `json:"priceMax"`
	// PreviousPrice is the prior session's exchange reference price in rials.
	PreviousPrice Decimal `json:"priceYesterday"`
	// Open is the first traded price in rials.
	Open Decimal `json:"priceFirst"`
	// ClosingSnapshot contains the date, close, last price and trading totals.
	ClosingSnapshot
}

// MarketPriceBatch returns the CDN's bulk daily-price archive. The provider
// can return a large response with observations from multiple dates.
func (c *Client) MarketPriceBatch(ctx context.Context) ([]MarketPriceBatchRow, error) {
	var wire struct {
		Rows []MarketPriceBatchRow `json:"closingPriceDailyAllInst"`
	}
	err := c.getJSON(ctx, "ClosingPrice/GetClosingPriceDailyAllInst", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Rows != nil, "closingPriceDailyAllInst")
	})
	if err != nil {
		return nil, err
	}
	return wire.Rows, nil
}

// DailyPricesCSV downloads the provider's daily-history CSV as received.
func (c *Client) DailyPricesCSV(ctx context.Context, code InsCode) ([]byte, error) {
	return c.DailyPricesCSVWithPrefix(ctx, code, "0")
}

// MarketWatchExcel downloads the exchange's market-watch workbook. Formatted
// selects the CDN's display formatting for the Excel export.
func (c *Client) MarketWatchExcel(ctx context.Context, formatted bool) ([]byte, error) {
	const workbookType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	return c.getFile(ctx, "ClosingPrice/GetMarketWatchExcel", workbookType, func(body []byte) bool {
		workbook, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
		if err != nil {
			return false
		}
		entry, err := workbook.Open("xl/workbook.xml")
		if err != nil {
			return false
		}
		entry.Close()
		return true
	}, boolPart(formatted))
}

// ServerTime returns the CDN's reported server time in UTC.
func (c *Client) ServerTime(ctx context.Context) (time.Time, error) {
	resp, err := c.request(ctx, "StaticData/GetTime", "", "text/plain")
	if err != nil {
		return time.Time{}, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return time.Time{}, &ResponseError{Path: resp.Request.URL.EscapedPath(), Err: err}
	}
	t, err := time.Parse("01/02/2006 15:04:05", strings.TrimSpace(string(data)))
	if err != nil {
		return time.Time{}, &ResponseError{Path: resp.Request.URL.EscapedPath(), Err: fmt.Errorf("invalid server clock: %w", err)}
	}
	return t, nil
}

// DailyPricesCSVWithPrefix downloads daily prices with a caller-provided
// value in the export's TICKER column.
func (c *Client) DailyPricesCSVWithPrefix(ctx context.Context, code InsCode, ticker Symbol) ([]byte, error) {
	return c.getCSV(ctx, "ClosingPrice/GetClosingPriceDailyListCSV", "<TICKER>,<DTYYYYMMDD>,", code, textPart(ticker))
}

// FuturesCSV downloads the futures-watch CSV for the selected flow.
func (c *Client) FuturesCSV(ctx context.Context, flow Flow) ([]byte, error) {
	return c.getCSV(ctx, "Instrument/GetInstrumentFutureMarketWatchCSV", "<نماد>,", flow)
}

// OptionsCSV downloads the options-watch CSV for the selected flow.
func (c *Client) OptionsCSV(ctx context.Context, flow Flow) ([]byte, error) {
	return c.getCSV(ctx, "Instrument/GetInstrumentOptionMarketWatchCSV", "<نماد>,", flow)
}

// IntradayInterval is the provider's CSV aggregation interval in minutes.
type IntradayInterval int

const (
	// TwoMinuteIntraday selects two-minute bars.
	TwoMinuteIntraday IntradayInterval = 2
	// ThirtyMinuteIntraday selects thirty-minute bars.
	ThirtyMinuteIntraday IntradayInterval = 30
)

// IntradayBarsCSV downloads the latest intraday table for the requested interval.
func (c *Client) IntradayBarsCSV(ctx context.Context, code InsCode, interval IntradayInterval, label Symbol) ([]byte, error) {
	return c.getCSV(ctx, "Trade/GetTradeIntraDayCSV", "زمان,", code, nonnegative(interval), textPart(label))
}

func (c *Client) getCSV(ctx context.Context, route, header string, parts ...pathPart) ([]byte, error) {
	return c.getFile(ctx, route, "text/csv", func(body []byte) bool {
		body = bytes.TrimPrefix(bytes.TrimSpace(body), []byte("\xef\xbb\xbf"))
		return bytes.HasPrefix(body, []byte(header))
	}, parts...)
}

// DisclosureFormat is a document representation offered by the CDN.
type DisclosureFormat int

const (
	// DisclosureSpreadsheet selects the spreadsheet representation.
	DisclosureSpreadsheet DisclosureFormat = 0
	// DisclosurePDF selects the PDF representation.
	DisclosurePDF DisclosureFormat = 1
)

// AttachmentOrder is the row order of an attachment from DisclosureAttachments.
type AttachmentOrder int

// DisclosureFile contains the provider's original file bytes and HTTP metadata.
type DisclosureFile struct {
	// ContentType is the media type sent by the CDN.
	ContentType string
	// ContentDisposition is the CDN's optional filename and disposition header.
	ContentDisposition string
	// Data is the original file content.
	Data []byte
}

// DownloadDisclosure downloads one available representation of a disclosure.
func (c *Client) DownloadDisclosure(ctx context.Context, tracingNo TracingNo, format DisclosureFormat) (DisclosureFile, error) {
	return c.downloadDisclosureFile(ctx, "Codal/GetContentFileByTracingNo", textPart(tracingNo), nonnegative(format))
}

// DownloadDisclosureAttachment downloads the attachment at the given row order.
func (c *Client) DownloadDisclosureAttachment(ctx context.Context, tracingNo TracingNo, row AttachmentOrder) (DisclosureFile, error) {
	return c.downloadDisclosureFile(ctx, "Codal/GetAttachmentContentFileByTracingNoAndRowOrder", textPart(tracingNo), nonnegative(row))
}

func (c *Client) downloadDisclosureFile(ctx context.Context, route string, parts ...pathPart) (DisclosureFile, error) {
	resp, err := c.request(ctx, route, "", "*/*", parts...)
	if err != nil {
		return DisclosureFile{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return DisclosureFile{}, &ResponseError{Path: resp.Request.URL.EscapedPath(), Err: err}
	}
	mediaType := resp.Header.Get("Content-Type")
	disposition := resp.Header.Get("Content-Disposition")
	declared := strings.ToLower(mediaType)
	detected := http.DetectContentType(bytes.TrimSpace(body))
	kind, _, _ := strings.Cut(disposition, ";")
	problem := strings.Contains(declared, "json") || strings.Contains(declared, "html") ||
		strings.HasPrefix(detected, "text/html")
	if len(body) == 0 || (problem && !strings.EqualFold(strings.TrimSpace(kind), "attachment")) {
		return DisclosureFile{}, &ResponseError{Path: resp.Request.URL.EscapedPath(), Err: fmt.Errorf("unexpected disclosure file content type %q", mediaType)}
	}
	return DisclosureFile{ContentType: mediaType, ContentDisposition: disposition, Data: body}, nil
}
