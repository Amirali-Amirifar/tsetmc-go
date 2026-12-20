# tsetmc-go

A typed Go client for Iran’s public [TSETMC market-data API](https://www.tsetmc.com/). Fetch daily prices, individual trades, order-book updates, and market-wide archives with one Go package and no third-party dependencies.

کتابخانهٔ Go برای دریافت داده‌های عمومی بازار سرمایهٔ ایران از TSETMC.

[![Go 1.27+](https://img.shields.io/badge/Go-1.27%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![MIT license](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)

## Quick start

```sh
go get github.com/Amirali-Amirifar/tsetmc-go
```

The import path ends in `tsetmc-go`. The package name is `tsetmc`.

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Amirali-Amirifar/tsetmc-go"
)

func main() {
	client, err := tsetmc.NewClient(tsetmc.Config{})
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	const foolad tsetmc.InsCode = "46348559193224090"

	prices, err := client.DailyPrices(ctx, foolad, 5)
	if err != nil {
		log.Fatal(err)
	}
	for _, day := range prices {
		fmt.Printf("%d  close %s IRR  volume %d\n", day.Date, day.Close, day.Volume)
	}
}
```

Pass `0` as the last argument to request the full daily series. Search for a trading symbol or issuer with `SearchInstruments(ctx, "فولاد")`.

### Individual trades

```go
trades, err := client.LatestTrades(ctx, foolad)
if err != nil {
	log.Fatal(err)
}
for _, trade := range trades {
	if trade.Canceled == tsetmc.TradeActive {
		fmt.Printf("%06d  %s IRR × %d\n", trade.Time, trade.Price, trade.Quantity)
	}
}
```

Trades carry the exchange sequence, time to the second, price, quantity, and cancellation flag. For a dated session, call `TradeHistory(ctx, foolad, 20261219, tsetmc.IndividualTrades)`. Use `GroupedTrades` for the upstream grouped feed and `OrderBookHistory` for bid and offer level changes.

## Coverage

| Data | Example methods |
| --- | --- |
| Instruments and quotes | `SearchInstruments`, `InstrumentInfo`, `MarketWatch`, `MarketMap` |
| Prices and turnover | `DailyPrices`, `MarketDay`, `MarketPriceBatch`, `ChartPrices` |
| Trades and investor activity | `TradeHistory`, `TradeVolumes`, `OrderBookHistory`, `ClientTypeHistory` |
| Indices and capitalization | `IndexHistory`, `IndexConstituents`, `MarketValues` |
| Changes, shareholders, and supervision | `ShareChanges`, `PriceAdjustments`, `ShareholdersOn`, `TradingStates` |
| Funds and contracts | `ETF`, `FundDetail`, `Options`, `Futures`, `EnergyAuctions` |
| Disclosures and exports | `InstrumentDisclosures`, `DisclosureStatements`, `DailyPricesCSV`, `MarketWatchExcel` |

The client exposes 95 typed methods across the modern public TSETMC CDN, including JSON feeds, CSV exports, and Excel downloads.

## Types and upstream behavior

- **Identifiers stay exact.** `InsCode` handles the CDN’s integer and quoted-digit encodings and remains distinct from `ISIN` and `InstrumentID`.
- **Numbers retain their precision.** `Decimal` stores the exact decimal token. `Count` accepts integer quantities written with a decimal point or exponent and rejects fractional quantities.
- **Responses use documented structs.** Each method decodes its own response shape. Pointer fields preserve observed nulls, and the client preserves upstream row order, cancellation flags, and zero placeholders.
- **Access and coverage vary.** Public requests use no credentials. The CDN can return HTTP 403, 429, or 502, and some valid intraday responses are incomplete. Use `errors.As` to inspect `*tsetmc.HTTPError`, including `RetryAfter`, or `*tsetmc.ResponseError` for malformed payloads. The default timeout is 30 seconds. Supply an `http.Client` in `Config` for your transport and timeout settings.

## Development

Requires Go 1.27. The default test suite uses local HTTP fixtures.

```sh
go test ./...
go test -race ./...
go vet ./...
```

The opt-in smoke test calls the live CDN at one-second intervals.

```sh
TSETMC_LIVE_TEST=1 go test -run '^TestLive$' -v
```

When reporting an endpoint discrepancy, include the method, instrument code, date, status code, and a small response excerpt.

## License

[MIT](LICENSE) applies to the client code. Upstream data comes from TSETMC and its linked disclosure services.
