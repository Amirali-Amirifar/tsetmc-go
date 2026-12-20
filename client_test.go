package tsetmc

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"
)

const foolad InsCode = "46348559193224090"

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client, err := NewClient(Config{BaseURL: server.URL + "/api/"})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestDailyPricesPreservesWireValues(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `{"closingPriceDaily":[{"insCode":46348559193224090,"dEven":20261220,"pClosing":100.10,"qTotCap":9007199254740993.00,"zTotTran":7.0,"qTotTran5J":9e3},{"insCode":"46348559193224090","dEven":0,"pClosing":0,"zTotTran":0,"futureField":true}]}`)
	})
	days, err := client.DailyPrices(t.Context(), foolad, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(days) != 2 || days[0].InsCode != foolad || days[1].InsCode != foolad ||
		days[0].Close != "100.10" || days[0].Value != "9007199254740993.00" ||
		days[0].TradeCount != 7 || days[0].Volume != 9000 ||
		days[1].Date != 0 || days[1].TradeCount != 0 {
		t.Fatalf("daily rows = %+v", days)
	}
}

func TestTradeHistoryPreservesCanceledAndNullFields(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `{"tradeHistory":[{"insCode":null,"dEven":0,"nTran":91,"hEven":93001,"qTitTran":6,"pTran":1234,"canceled":1},{"insCode":"46348559193224090","dEven":20261220,"nTran":17,"canceled":0}]}`)
	})
	trades, err := client.TradeHistory(t.Context(), foolad, 20261220, IndividualTrades)
	if err != nil {
		t.Fatal(err)
	}
	if len(trades) != 2 || trades[0].InsCode != nil || trades[0].Date != 0 ||
		trades[0].Canceled != 1 || trades[0].Sequence != 91 || trades[0].Time != 93001 ||
		trades[1].InsCode == nil || *trades[1].InsCode != foolad || trades[1].Sequence != 17 {
		t.Fatalf("trade rows = %+v", trades)
	}
}

func TestEmptyTradeHistory(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `{"tradeHistory":[]}`)
	})
	trades, err := client.TradeHistory(t.Context(), foolad, 20070311, IndividualTrades)
	if err != nil || trades == nil || len(trades) != 0 {
		t.Fatalf("empty trade history = %#v, error = %v", trades, err)
	}
}

func TestResponseErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
	}{
		{"missing wrapper", `{"marketwatch":[]}`},
		{"null wrapper", `{"closingPriceDaily":null}`},
		{"wrong wrapper shape", `{"closingPriceDaily":{}}`},
		{"html", `<html>access denied</html>`},
		{"invalid precision", `{"closingPriceDaily":[{"zTotTran":1.5}]}`},
		{"integer overflow", `{"closingPriceDaily":[{"zTotTran":9223372036854775808.0}]}`},
		{"invalid instrument code", `{"closingPriceDaily":[{"insCode":1.5}]}`},
		{"extra JSON", `{"closingPriceDaily":[]} {"closingPriceDaily":[]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
				io.WriteString(w, tc.body)
			})
			days, err := client.DailyPrices(t.Context(), foolad, 0)
			var response *ResponseError
			if !errors.As(err, &response) || days != nil {
				t.Fatalf("expected ResponseError and no records, got %v, %v", days, err)
			}
		})
	}
}

func TestHTTPError(t *testing.T) {
	for _, status := range []int{http.StatusForbidden, http.StatusTooManyRequests, http.StatusBadGateway} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var numberOfRequests atomic.Int32
			client := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
				numberOfRequests.Add(1)
				w.Header().Set("Retry-After", "15")
				w.WriteHeader(status)
			})
			_, err := client.DailyPrices(t.Context(), foolad, 0)
			var response *HTTPError
			if !errors.As(err, &response) || response.StatusCode != status || response.RetryAfter != "15" {
				t.Fatalf("expected HTTP %d with Retry-After, got %v", status, err)
			}
			if seen := numberOfRequests.Load(); seen != 1 {
				t.Fatalf("number of requests = %d, want 1", seen)
			}
		})
	}
}

func TestRequestCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	started := make(chan struct{})
	client := testClient(t, func(_ http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	})
	result := make(chan error, 1)
	go func() {
		_, err := client.DailyPrices(ctx, foolad, 0)
		result <- err
	}()

	select {
	case <-started:
	case err := <-result:
		t.Fatalf("request finished before cancellation: %v", err)
	case <-time.After(5 * time.Second):
		t.Fatal("request did not reach test server")
	}
	cancel()
	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("request error = %v, want context cancellation", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("request did not stop after cancellation")
	}
}

func TestEscapedSearchText(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		const want = "/api/Instrument/GetInstrumentSearch/%D9%81%D9%88%D9%84%D8%A7%D8%AF%20%2F%3F%23"
		if r.URL.RequestURI() != want {
			t.Errorf("path = %s, want %s", r.URL.RequestURI(), want)
		}
		io.WriteString(w, `{"instrumentSearch":[]}`)
	})
	if _, err := client.SearchInstruments(t.Context(), "فولاد /?#"); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidInput(t *testing.T) {
	client := testClient(t, func(w http.ResponseWriter, _ *http.Request) {
		t.Error("invalid input reached the transport")
		w.WriteHeader(http.StatusBadRequest)
	})
	if _, err := client.DailyPrices(t.Context(), "12x", 0); err == nil {
		t.Error("invalid instrument code was accepted")
	}
	if _, err := client.MarketDay(t.Context(), 20260230); err == nil {
		t.Error("invalid calendar date was accepted")
	}
	if _, err := client.DailyPrices(t.Context(), foolad, -1); err == nil {
		t.Error("negative result limit was accepted")
	}
	if _, err := NewClient(Config{BaseURL: "https://example.com/api?key=value"}); err == nil {
		t.Error("base URL query string was accepted")
	}
}

func TestMarketWatchWorkbook(t *testing.T) {
	var fixture bytes.Buffer
	archive := zip.NewWriter(&fixture)
	entry, err := archive.Create("xl/workbook.xml")
	if err != nil {
		t.Fatal(err)
	}
	io.WriteString(entry, "<workbook/>")
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name      string
		formatted bool
		path      string
		body      []byte
	}{
		{"unformatted workbook", false, "/api/ClosingPrice/GetMarketWatchExcel/false", fixture.Bytes()},
		{"formatted workbook", true, "/api/ClosingPrice/GetMarketWatchExcel/true", fixture.Bytes()},
		{"HTML rejection", true, "/api/ClosingPrice/GetMarketWatchExcel/true", []byte("<html>error</html>")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != tc.path {
					t.Errorf("path = %s, want %s", r.URL.Path, tc.path)
				}
				w.Write(tc.body)
			})
			got, err := client.MarketWatchExcel(t.Context(), tc.formatted)
			if bytes.Equal(tc.body, fixture.Bytes()) {
				if err != nil || !bytes.Equal(got, tc.body) {
					t.Fatalf("workbook length = %d, error = %v", len(got), err)
				}
			} else {
				var response *ResponseError
				if !errors.As(err, &response) {
					t.Fatalf("expected ResponseError, got %v", err)
				}
			}
		})
	}
}

func TestDecimalPrecision(t *testing.T) {
	const input = `"9007199254740993.10"`
	var value Decimal
	if err := json.Unmarshal([]byte(input), &value); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(value)
	if err != nil || string(out) != "9007199254740993.10" {
		t.Fatalf("decimal JSON = %s, error = %v", out, err)
	}
}

func TestLive(t *testing.T) {
	if os.Getenv("TSETMC_LIVE_TEST") != "1" {
		t.Skip("set TSETMC_LIVE_TEST=1 to call the public TSETMC CDN")
	}
	client, err := NewClient(Config{})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		call func() error
	}{
		{"daily", func() error {
			_, err := client.DailyPrices(t.Context(), foolad, 5)
			return err
		}},
		{"market archive", func() error {
			_, err := client.MarketDay(t.Context(), 20241214)
			return err
		}},
		{"latest trades", func() error {
			_, err := client.LatestTrades(t.Context(), foolad)
			return err
		}},
		{"dated trades", func() error {
			_, err := client.TradeHistory(t.Context(), foolad, 20261219, IndividualTrades)
			return err
		}},
		{"order book", func() error {
			_, err := client.OrderBookHistory(t.Context(), foolad, 20241214)
			return err
		}},
	}
	for i, tc := range cases {
		if i != 0 {
			time.Sleep(time.Second)
		}
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.call(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
