package tsetmc

import (
	"context"
	"encoding/json"
)

// MarketValues returns the exchange's dated aggregate market capitalization for a flow.
func (c *Client) MarketValues(ctx context.Context, flow Flow, top Limit) ([]MarketValuePoint, error) {
	var wire struct {
		Value []MarketValuePoint `json:"marketValue"`
	}
	err := c.getJSON(ctx, "MarketData/GetMarketValueByFlow", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "marketValue")
	}, flow, nonnegative(top))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// MarketInstrumentStatistics returns the CDN's bulk instrument statistics.
func (c *Client) MarketInstrumentStatistics(ctx context.Context) ([]InstrumentStatistic, error) {
	var wire struct {
		Value []InstrumentStatistic `json:"instrumentStatistic"`
	}
	err := c.getJSON(ctx, "MarketData/GetInstStatAll", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instrumentStatistic")
	})
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// MessagesOn returns supervisor messages matching a date and trading symbol.
func (c *Client) MessagesOn(ctx context.Context, date Date, symbol Symbol) ([]ExchangeMessage, error) {
	var wire struct {
		Value []ExchangeMessage `json:"msg"`
	}
	err := c.getJSON(ctx, "Msg/GetMsgByDevenAndLVal18AFC", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "msg")
	}, isoDatePart(date), textPart(symbol))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// InstrumentInfo returns the current instrument profile, EPS snapshot and exchange metadata.
func (c *Client) InstrumentInfo(ctx context.Context, code InsCode) (InstrumentInfo, error) {
	var wire struct {
		Value *InstrumentInfo `json:"instrumentInfo"`
	}
	err := c.getJSON(ctx, "Instrument/GetInstrumentInfo", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instrumentInfo")
	}, code)
	if err != nil {
		return InstrumentInfo{}, err
	}
	return *wire.Value, nil
}

// InstrumentIdentity returns instrument and sector identifiers.
func (c *Client) InstrumentIdentity(ctx context.Context, code InsCode) (InstrumentIdentity, error) {
	var wire struct {
		Value *InstrumentIdentity `json:"instrumentIdentity"`
	}
	err := c.getJSON(ctx, "Instrument/GetInstrumentIdentity", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instrumentIdentity")
	}, code)
	if err != nil {
		return InstrumentIdentity{}, err
	}
	return *wire.Value, nil
}

// InstrumentOn returns the provider's metadata snapshot for one date.
func (c *Client) InstrumentOn(ctx context.Context, code InsCode, date Date) (InstrumentReference, error) {
	var wire struct {
		Value *InstrumentReference `json:"instrumentHistory"`
	}
	err := c.getJSON(ctx, "Instrument/GetInstrumentHistory", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instrumentHistory")
	}, code, date)
	if err != nil {
		return InstrumentReference{}, err
	}
	return *wire.Value, nil
}

// SearchInstruments searches the CDN by symbol or issuer name.
func (c *Client) SearchInstruments(ctx context.Context, query SearchText) ([]InstrumentMatch, error) {
	var wire struct {
		Value []InstrumentMatch `json:"instrumentSearch"`
	}
	err := c.getJSON(ctx, "Instrument/GetInstrumentSearch", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instrumentSearch")
	}, textPart(query))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// ShareChanges returns published changes to an instrument's share count.
func (c *Client) ShareChanges(ctx context.Context, code InsCode) ([]ShareChange, error) {
	var wire struct {
		Value []ShareChange `json:"instrumentShareChange"`
	}
	err := c.getJSON(ctx, "Instrument/GetInstrumentShareChange", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instrumentShareChange")
	}, code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// ShareChangesByFlow returns published share-count changes for a market flow.
func (c *Client) ShareChangesByFlow(ctx context.Context, flow Flow, top Limit) ([]ShareChange, error) {
	var wire struct {
		Value []ShareChange `json:"instrumentShareChange"`
	}
	err := c.getJSON(ctx, "Instrument/GetInstrumentShareChangeByFlow", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instrumentShareChange")
	}, flow, nonnegative(top))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// PriceAdjustments returns the provider's price-reference adjustments.
func (c *Client) PriceAdjustments(ctx context.Context, code InsCode) ([]PriceAdjustment, error) {
	var wire struct {
		Value []PriceAdjustment `json:"priceAdjust"`
	}
	err := c.getJSON(ctx, "ClosingPrice/GetPriceAdjustList", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "priceAdjust")
	}, code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// PriceAdjustmentsByFlow returns published price-reference adjustments for a market flow.
func (c *Client) PriceAdjustmentsByFlow(ctx context.Context, flow Flow, top Limit) ([]PriceAdjustment, error) {
	var wire struct {
		Value []PriceAdjustment `json:"priceAdjust"`
	}
	err := c.getJSON(ctx, "ClosingPrice/GetPriceAdjustByFlow", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "priceAdjust")
	}, flow, nonnegative(top))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// TradingStatesOn returns the instrument's published trading states on a session date.
func (c *Client) TradingStatesOn(ctx context.Context, code InsCode, date Date) ([]TradingState, error) {
	var wire struct {
		Value []TradingState `json:"instrumentState"`
	}
	err := c.getJSON(ctx, "MarketData/GetInstrumentState", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instrumentState")
	}, code, date)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// TradingStates returns the instrument's published state history.
func (c *Client) TradingStates(ctx context.Context, code InsCode) ([]TradingState, error) {
	var wire struct {
		Value []TradingState `json:"instrumentState"`
	}
	err := c.getJSON(ctx, "MarketData/GetInstrumentStateAll", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instrumentState")
	}, code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// RecentTradingStates returns recent trading-state updates.
func (c *Client) RecentTradingStates(ctx context.Context, top Limit) ([]TradingState, error) {
	var wire struct {
		Value []TradingState `json:"instrumentState"`
	}
	err := c.getJSON(ctx, "MarketData/GetInstrumentStateTop", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instrumentState")
	}, nonnegative(top))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// InstrumentStatistics returns the provider's instrument metrics and metric codes.
func (c *Client) InstrumentStatistics(ctx context.Context, code InsCode) ([]InstrumentStatistic, error) {
	var wire struct {
		Value []InstrumentStatistic `json:"instrumentStatistic"`
	}
	err := c.getJSON(ctx, "MarketData/GetInstrumentStatistic", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instrumentStatistic")
	}, code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// PriceThresholds returns published minimum and maximum permitted trading prices.
func (c *Client) PriceThresholds(ctx context.Context, code InsCode, date Date) ([]PriceThreshold, error) {
	var wire struct {
		Value []PriceThreshold `json:"staticThreshold"`
	}
	err := c.getJSON(ctx, "MarketData/GetStaticThreshold", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "staticThreshold")
	}, code, date)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// MarketOverview returns market activity, index levels and current exchange status.
func (c *Client) MarketOverview(ctx context.Context, flow Flow) (MarketOverview, error) {
	var wire struct {
		Value *MarketOverview `json:"marketOverview"`
	}
	err := c.getJSON(ctx, "MarketData/GetMarketOverview", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "marketOverview")
	}, flow)
	if err != nil {
		return MarketOverview{}, err
	}
	return *wire.Value, nil
}

// SectorSummaries returns sector records with the four provider-coded counters.
func (c *Client) SectorSummaries(ctx context.Context) ([]SectorSummary, error) {
	var wire struct {
		Value []SectorSummary `json:"sectorSummeries"`
	}
	err := c.getJSON(ctx, "MarketData/GetSectorsSummary", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "sectorSummeries")
	})
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// TopSectors returns sector capitalization and trading activity.
func (c *Client) TopSectors(ctx context.Context, top Limit) ([]SectorActivity, error) {
	var wire struct {
		Value []SectorActivity `json:"sectorTop"`
	}
	err := c.getJSON(ctx, "MarketData/GetSectorTop", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "sectorTop")
	}, nonnegative(top))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// ContractBreakdown returns aggregate activity by contract type for a flow.
func (c *Client) ContractBreakdown(ctx context.Context, flow Flow) ([]ContractActivity, error) {
	var wire struct {
		Value []ContractActivity `json:"contractBreakDown"`
	}
	err := c.getJSON(ctx, "MarketData/GetContractBreakDownByFlow", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "contractBreakDown")
	}, flow)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// TopTrades returns the exchange's ranked instruments for the requested ranking.
func (c *Client) TopTrades(ctx context.Context, kind TradeRanking, flow Flow, top Limit) ([]Quote, error) {
	var wire struct {
		Value []Quote `json:"tradeTop"`
	}
	err := c.getJSON(ctx, "ClosingPrice/GetTradeTop", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "tradeTop")
	}, textPart(kind), flow, nonnegative(top))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// TopMarketCapitalizations returns instruments ranked by their published capitalization change.
func (c *Client) TopMarketCapitalizations(ctx context.Context, kind CapitalizationRanking, flow Flow, top Limit) ([]CapitalizationChange, error) {
	var wire struct {
		Value []CapitalizationChange `json:"marketCap"`
	}
	err := c.getJSON(ctx, "ClosingPrice/GetMarketCap", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "marketCap")
	}, textPart(kind), flow, nonnegative(top))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// TopOrderBookLevels returns best bid or offer levels ranked by the exchange.
func (c *Client) TopOrderBookLevels(ctx context.Context, kind OrderBookRanking, flow Flow, top Limit) ([]RankedOrderBookLevel, error) {
	var wire struct {
		Value []RankedOrderBookLevel `json:"bestLimitsTop"`
	}
	err := c.getJSON(ctx, "BestLimits/GetBestLimitsTop", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "bestLimitsTop")
	}, textPart(kind), flow, nonnegative(top))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// Supervision returns supervision information for an instrument.
func (c *Client) Supervision(ctx context.Context, code InsCode) (Supervision, error) {
	var wire struct {
		Value *Supervision `json:"supervision"`
	}
	err := c.getJSON(ctx, "Supervision/GetSupervisionByInsCode", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "supervision")
	}, code)
	if err != nil {
		return Supervision{}, err
	}
	return *wire.Value, nil
}

// SupervisionList returns supervision information for an exchange and list kind.
func (c *Client) SupervisionList(ctx context.Context, source SourceID, kind SupervisionKind) ([]Supervision, error) {
	var wire struct {
		Value []Supervision `json:"supervision"`
	}
	err := c.getJSON(ctx, "Supervision/GetSupervisionListBySourceID", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "supervision")
	}, nonnegative(source), nonnegative(kind))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// InstrumentMessages returns supervisor messages for one instrument.
func (c *Client) InstrumentMessages(ctx context.Context, code InsCode) ([]ExchangeMessage, error) {
	var wire struct {
		Value []ExchangeMessage `json:"msg"`
	}
	err := c.getJSON(ctx, "Msg/GetMsgByInsCode", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "msg")
	}, code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// MarketMessages returns recent supervisor messages for a market flow.
func (c *Client) MarketMessages(ctx context.Context, flow Flow, top Limit) ([]ExchangeMessage, error) {
	var wire struct {
		Value []ExchangeMessage `json:"msg"`
	}
	err := c.getJSON(ctx, "Msg/GetMsgByFlow", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "msg")
	}, flow, nonnegative(top))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// ReferenceData returns exchange lookup codes and their labels.
func (c *Client) ReferenceData(ctx context.Context) ([]ReferenceEntry, error) {
	var wire struct {
		Value []ReferenceEntry `json:"staticData"`
	}
	err := c.getJSON(ctx, "StaticData/GetStaticData", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "staticData")
	})
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}
