package tsetmc

import (
	"context"
	"encoding/json"
)

// FutureContract returns the settlement terms and position limits for a futures contract.
func (c *Client) FutureContract(ctx context.Context, isin ISIN) (FutureContract, error) {
	var wire struct {
		Value *FutureContract `json:"instrumentFuture"`
	}
	err := c.getJSON(ctx, "Instrument/GetInstrumentFutureByCIsin", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instrumentFuture")
	}, textPart(isin))
	if err != nil {
		return FutureContract{}, err
	}
	return *wire.Value, nil
}

// OptionContract returns terms and open positions for one option contract.
func (c *Client) OptionContract(ctx context.Context, instrumentID InstrumentID) (OptionContract, error) {
	var wire struct {
		Value *OptionContract `json:"instrumentOption"`
	}
	err := c.getJSON(ctx, "Instrument/GetInstrumentOptionByInstrumentID", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instrumentOption")
	}, textPart(instrumentID))
	if err != nil {
		return OptionContract{}, err
	}
	return *wire.Value, nil
}

// DisclosureStatements returns filing metadata and XML content for the requested report page.
func (c *Client) DisclosureStatements(ctx context.Context, report ReportType, subtype ReportSubtype, page ReportPage, code InsCode) ([]DisclosureStatement, error) {
	var wire struct {
		Value []DisclosureStatement `json:"statemetnContent"`
	}
	err := c.getJSON(ctx, "Codal/GetStatementContentByInsCode", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "statemetnContent")
	}, nonnegative(report), nonnegative(subtype), signedPart(page), code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// StaticContent returns published content for a website topic.
func (c *Client) StaticContent(ctx context.Context, topic ContentTopic) ([]StaticContent, error) {
	var wire struct {
		Value []StaticContent `json:"staticContent"`
	}
	err := c.getJSON(ctx, "StaticData/GetStaticContent", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "staticContent")
	}, textPart(topic))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// EnergyAuctionOrders returns the auction order levels for a side.
func (c *Client) EnergyAuctionOrders(ctx context.Context, id AuctionID, side AuctionSide) ([]EnergyOrder, error) {
	var wire struct {
		Value []EnergyOrder `json:"auctionOrder"`
	}
	err := c.getJSON(ctx, "Energy/GetAuctionOrderById", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "auctionOrder")
	}, nonnegative(id), textPart(side))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// Options returns paired call and put contracts in the exchange's options watch.
func (c *Client) Options(ctx context.Context, flow Flow) ([]OptionPair, error) {
	var wire struct {
		Value []OptionPair `json:"instrumentOptMarketWatch"`
	}
	err := c.getJSON(ctx, "Instrument/GetInstrumentOptionMarketWatch", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instrumentOptMarketWatch")
	}, flow)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// Futures returns the exchange's futures watch.
func (c *Client) Futures(ctx context.Context, flow Flow) ([]Future, error) {
	var wire struct {
		Value []Future `json:"instrumentFtMarketWatch"`
	}
	err := c.getJSON(ctx, "Instrument/GetInstrumentFutureMarketWatch", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instrumentFtMarketWatch")
	}, flow)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// RecentDisclosures returns the latest Codal letter metadata on the TSETMC CDN.
func (c *Client) RecentDisclosures(ctx context.Context, top Limit) ([]Disclosure, error) {
	var wire struct {
		Value []Disclosure `json:"preparedData"`
	}
	err := c.getJSON(ctx, "Codal/GetPreparedData", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "preparedData")
	}, nonnegative(top))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// InstrumentDisclosures returns Codal letter metadata for one instrument.
func (c *Client) InstrumentDisclosures(ctx context.Context, top Limit, code InsCode) ([]Disclosure, error) {
	var wire struct {
		Value []Disclosure `json:"preparedData"`
	}
	err := c.getJSON(ctx, "Codal/GetPreparedDataByInsCode", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "preparedData")
	}, nonnegative(top), code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// DisclosurePublisher returns the publisher profile for a symbol.
func (c *Client) DisclosurePublisher(ctx context.Context, symbol Symbol) (DisclosurePublisher, error) {
	var wire struct {
		Value *DisclosurePublisher `json:"codalPublisher"`
	}
	err := c.getJSON(ctx, "Codal/GetCodalPublisherBySymbol", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "codalPublisher")
	}, textPart(symbol))
	if err != nil {
		return DisclosurePublisher{}, err
	}
	return *wire.Value, nil
}

// DisclosureAttachmentsByRow returns attachment metadata for a disclosure row.
func (c *Client) DisclosureAttachmentsByRow(ctx context.Context, rowID DisclosureRowID) ([]DisclosureAttachment, error) {
	var wire struct {
		Value []DisclosureAttachment `json:"fileAttachment"`
	}
	err := c.getJSON(ctx, "Codal/GetFileAttachmentByMainTableRowId", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "fileAttachment")
	}, nonnegative(rowID))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// DisclosureAttachments returns attachment metadata for a Codal tracing number.
func (c *Client) DisclosureAttachments(ctx context.Context, tracingNo TracingNo) ([]DisclosureAttachment, error) {
	var wire struct {
		Value []DisclosureAttachment `json:"fileAttachment"`
	}
	err := c.getJSON(ctx, "Codal/GetFileAttachmentByTracingNo", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "fileAttachment")
	}, textPart(tracingNo))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// EnergyAuction returns terms and market details for an energy auction.
func (c *Client) EnergyAuction(ctx context.Context, id AuctionID) (EnergyAuction, error) {
	var wire struct {
		Value *EnergyAuction `json:"auction"`
	}
	err := c.getJSON(ctx, "Energy/GetAuctionById", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "auction")
	}, nonnegative(id))
	if err != nil {
		return EnergyAuction{}, err
	}
	return *wire.Value, nil
}

// EnergyAuctions returns energy auctions for the requested phase and category.
func (c *Client) EnergyAuctions(ctx context.Context, phase AuctionPhase, top Limit, kind AuctionKind) ([]EnergyAuction, error) {
	var wire struct {
		Value []EnergyAuction `json:"auctionListItem"`
	}
	err := c.getJSON(ctx, "Energy/GetGetAuctionListItemByType", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "auctionListItem")
	}, textPart(phase), nonnegative(top), nonnegative(kind))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// EnergyAuctionTrades returns trades published on the requested auction.
func (c *Client) EnergyAuctionTrades(ctx context.Context, id AuctionID) ([]EnergyTrade, error) {
	var wire struct {
		Value []EnergyTrade `json:"auctionTrade"`
	}
	err := c.getJSON(ctx, "Energy/GetAuctionTradeById", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "auctionTrade")
	}, nonnegative(id))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// EnergyInstrumentTrades returns instrument-level auction trades.
func (c *Client) EnergyInstrumentTrades(ctx context.Context, id AuctionID) ([]EnergyTrade, error) {
	var wire struct {
		Value []EnergyTrade `json:"auctionTrade"`
	}
	err := c.getJSON(ctx, "Energy/GetInstrumentTradeByAuctionId", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "auctionTrade")
	}, nonnegative(id))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// EnergyOverview returns the exchange's auction totals.
func (c *Client) EnergyOverview(ctx context.Context, flow Flow) (EnergyAuctionOverview, error) {
	var wire struct {
		Value *EnergyAuctionOverview `json:"auctionOverview"`
	}
	err := c.getJSON(ctx, "Energy/GetAuctionOverview", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "auctionOverview")
	}, flow)
	if err != nil {
		return EnergyAuctionOverview{}, err
	}
	return *wire.Value, nil
}

// PowerOverview returns the provider's electricity-market totals.
func (c *Client) PowerOverview(ctx context.Context, flow Flow) (PowerOverview, error) {
	var wire struct {
		Value *PowerOverview `json:"powerOverview"`
	}
	err := c.getJSON(ctx, "Energy/GetPowerOverview", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "powerOverview")
	}, flow)
	if err != nil {
		return PowerOverview{}, err
	}
	return *wire.Value, nil
}

// TopPowerOrderBookLevels returns ranked electricity bid or offer levels.
func (c *Client) TopPowerOrderBookLevels(ctx context.Context, kind PowerOrderBookRanking, flow Flow, top Limit, load PowerLoadType) ([]RankedOrderBookLevel, error) {
	var wire struct {
		Value []RankedOrderBookLevel `json:"bestLimitsTop"`
	}
	err := c.getJSON(ctx, "BestLimits/GetBestLimitsTopPower", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "bestLimitsTop")
	}, textPart(kind), flow, nonnegative(top), nonnegative(load))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// LearningTopics returns the CDN's educational topics and file references.
func (c *Client) LearningTopics(ctx context.Context) ([]LearningTopic, error) {
	var wire struct {
		Value []LearningTopic `json:"learningTopics"`
	}
	err := c.getJSON(ctx, "Learning/GetLearningTopics", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "learningTopics")
	})
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}
