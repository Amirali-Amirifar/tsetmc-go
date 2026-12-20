package tsetmc

import (
	"context"
	"encoding/json"
)

// LatestOrderBookHistory returns the CDN's last-session order-book changes.
func (c *Client) LatestOrderBookHistory(ctx context.Context, code InsCode) ([]OrderBookUpdate, error) {
	var wire struct {
		Value []OrderBookUpdate `json:"bestLimitsHistory"`
	}
	err := c.getJSON(ctx, "BestLimits/GetBestLimitsLastDayHistory", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "bestLimitsHistory")
	}, code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// LatestClosingPriceHistory returns last-session closing-price snapshots.
func (c *Client) LatestClosingPriceHistory(ctx context.Context, code InsCode) ([]ClosingSnapshot, error) {
	var wire struct {
		Value []ClosingSnapshot `json:"closingPriceHistory"`
	}
	err := c.getJSON(ctx, "ClosingPrice/GetClosingPriceLastDayHistory", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "closingPriceHistory")
	}, code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// ChartSymbols returns the trading symbols recognized by the exchange chart.
func (c *Client) ChartSymbols(ctx context.Context, query SearchText, top Limit) ([]ChartSymbol, error) {
	var wire struct {
		Value []ChartSymbol `json:"instrumentSearch"`
	}
	err := c.getJSON(ctx, "Instrument/GetInstrumentChartSymbolSearch", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instrumentSearch")
	}, textPart(query), nonnegative(top))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// TradeVolumes returns latest-session volume buckets by traded price.
func (c *Client) TradeVolumes(ctx context.Context, code InsCode) ([]TradeVolume, error) {
	var wire struct {
		Value []TradeVolume `json:"tradeVolume"`
	}
	err := c.getJSON(ctx, "Trade/GetTradeVolume", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "tradeVolume")
	}, code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// DailyPrices returns up to top official daily price records. Zero requests the complete series.
func (c *Client) DailyPrices(ctx context.Context, code InsCode, top Limit) ([]DailyPrice, error) {
	var wire struct {
		Value []DailyPrice `json:"closingPriceDaily"`
	}
	err := c.getJSON(ctx, "ClosingPrice/GetClosingPriceDailyList", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "closingPriceDaily")
	}, code, nonnegative(top))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// DailyPriceOn returns the official daily price record for one instrument and session.
func (c *Client) DailyPriceOn(ctx context.Context, code InsCode, date Date) (DailyPrice, error) {
	var wire struct {
		Value *DailyPrice `json:"closingPriceDaily"`
	}
	err := c.getJSON(ctx, "ClosingPrice/GetClosingPriceDaily", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "closingPriceDaily")
	}, code, date)
	if err != nil {
		return DailyPrice{}, err
	}
	return *wire.Value, nil
}

// MarketDay returns instruments with trades on the requested exchange date.
func (c *Client) MarketDay(ctx context.Context, date Date) ([]MarketDayPrice, error) {
	var wire struct {
		Value []MarketDayPrice `json:"closingPriceDailyHistoryWithInstDetails"`
	}
	err := c.getJSON(ctx, "ClosingPrice/GetInstrmentsHistoryInDay", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "closingPriceDailyHistoryWithInstDetails")
	}, date)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// ChartPrices returns chart observations at the requested upstream resolution.
func (c *Client) ChartPrices(ctx context.Context, code InsCode, resolution Resolution) ([]ChartPrice, error) {
	var wire struct {
		Value []ChartPrice `json:"closingPriceChartData"`
	}
	err := c.getJSON(ctx, "ClosingPrice/GetChartData", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "closingPriceChartData")
	}, code, textPart(resolution))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// ClosingPriceHistory returns intraday snapshots of aggregate trading and prices.
func (c *Client) ClosingPriceHistory(ctx context.Context, code InsCode, date Date) ([]ClosingSnapshot, error) {
	var wire struct {
		Value []ClosingSnapshot `json:"closingPriceHistory"`
	}
	err := c.getJSON(ctx, "ClosingPrice/GetClosingPriceHistory", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "closingPriceHistory")
	}, code, date)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// ClosingPriceInfo returns the latest quote and instrument state.
func (c *Client) ClosingPriceInfo(ctx context.Context, code InsCode) (Quote, error) {
	var wire struct {
		Value *Quote `json:"closingPriceInfo"`
	}
	err := c.getJSON(ctx, "ClosingPrice/GetClosingPriceInfo", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "closingPriceInfo")
	}, code)
	if err != nil {
		return Quote{}, err
	}
	return *wire.Value, nil
}

// InstrumentCalendar returns the instrument's dated close and volume observations.
func (c *Client) InstrumentCalendar(ctx context.Context, code InsCode) ([]CalendarPrice, error) {
	var wire struct {
		Value []CalendarPrice `json:"instrumentCalendar"`
	}
	err := c.getJSON(ctx, "ClosingPrice/GetInstrumentCalendar", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instrumentCalendar")
	}, code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// LatestTrades returns the upstream trade records for the latest reported session.
func (c *Client) LatestTrades(ctx context.Context, code InsCode) ([]Trade, error) {
	var wire struct {
		Value []Trade `json:"trade"`
	}
	err := c.getJSON(ctx, "Trade/GetTrade", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "trade")
	}, code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// TradeHistory returns individual or grouped records as requested, including cancellation records.
func (c *Client) TradeHistory(ctx context.Context, code InsCode, date Date, mode TradeHistoryMode) ([]Trade, error) {
	var wire struct {
		Value []Trade `json:"tradeHistory"`
	}
	err := c.getJSON(ctx, "Trade/GetTradeHistory", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "tradeHistory")
	}, code, date, boolPart(mode))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// IntradayBars returns the latest upstream intraday OHLC and volume series.
func (c *Client) IntradayBars(ctx context.Context, code InsCode) ([]IntradayBar, error) {
	var wire struct {
		Value []IntradayBar `json:"tradeIntraDay"`
	}
	err := c.getJSON(ctx, "Trade/GetTradeIntraDay", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "tradeIntraDay")
	}, code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// OrderBook returns the latest published bid and offer levels.
func (c *Client) OrderBook(ctx context.Context, code InsCode) ([]OrderBookLevel, error) {
	var wire struct {
		Value []OrderBookLevel `json:"bestLimits"`
	}
	err := c.getJSON(ctx, "BestLimits", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "bestLimits")
	}, code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// OrderBookHistory returns the published order-book level updates for one session.
func (c *Client) OrderBookHistory(ctx context.Context, code InsCode, date Date) ([]OrderBookUpdate, error) {
	var wire struct {
		Value []OrderBookUpdate `json:"bestLimitsHistory"`
	}
	err := c.getJSON(ctx, "BestLimits", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "bestLimitsHistory")
	}, code, date)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// ClientType returns retail and institutional activity using the requested upstream view and scope.
func (c *Client) ClientType(ctx context.Context, code InsCode, view ClientTypeView, scope ClientTypeScope) (ClientFlow, error) {
	var wire struct {
		Value *ClientFlow `json:"clientType"`
	}
	err := c.getJSON(ctx, "ClientType/GetClientType", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "clientType")
	}, code, nonnegative(view), nonnegative(scope))
	if err != nil {
		return ClientFlow{}, err
	}
	return *wire.Value, nil
}

// MarketClientTypes returns the latest investor-class activity by instrument.
func (c *Client) MarketClientTypes(ctx context.Context) ([]ClientFlow, error) {
	var wire struct {
		Value []ClientFlow `json:"clientTypeAllDto"`
	}
	err := c.getJSON(ctx, "ClientType/GetClientTypeAll", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "clientTypeAllDto")
	})
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// ClientTypeHistory returns the instrument's historical investor-class activity.
func (c *Client) ClientTypeHistory(ctx context.Context, code InsCode) ([]HistoricalClientFlow, error) {
	var wire struct {
		Value []HistoricalClientFlow `json:"clientType"`
	}
	err := c.getJSON(ctx, "ClientType/GetClientTypeHistory", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "clientType")
	}, code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// ClientTypeOn returns historical investor-class activity for one date.
func (c *Client) ClientTypeOn(ctx context.Context, code InsCode, date Date) (HistoricalClientFlow, error) {
	var wire struct {
		Value *HistoricalClientFlow `json:"clientType"`
	}
	err := c.getJSON(ctx, "ClientType/GetClientTypeHistory", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "clientType")
	}, code, date)
	if err != nil {
		return HistoricalClientFlow{}, err
	}
	return *wire.Value, nil
}

// MarketWatch returns the exchange board for the requested filters.
func (c *Client) MarketWatch(ctx context.Context, options MarketWatchOptions) ([]MarketWatchEntry, error) {
	var wire struct {
		Value []MarketWatchEntry `json:"marketwatch"`
	}
	err := c.getJSON(ctx, "ClosingPrice/GetMarketWatch", options.query(), func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "marketwatch")
	})
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}
