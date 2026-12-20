package tsetmc

import (
	"context"
	"encoding/json"
)

// SelectedIndexLevels returns the exchange selection of current index levels.
func (c *Client) SelectedIndexLevels(ctx context.Context, flow Flow) ([]IndexObservation, error) {
	var wire struct {
		Value []IndexObservation `json:"indexB1"`
	}
	err := c.getJSON(ctx, "Index/GetIndexB1LastAll/SelectedIndexes", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "indexB1")
	}, flow)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// IndexHistory returns the published daily index levels.
func (c *Client) IndexHistory(ctx context.Context, code InsCode) ([]IndexDay, error) {
	var wire struct {
		Value []IndexDay `json:"indexB2"`
	}
	err := c.getJSON(ctx, "Index/GetIndexB2History", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "indexB2")
	}, code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// IndexIntraday returns the latest intraday observations for an index.
func (c *Client) IndexIntraday(ctx context.Context, code InsCode) ([]IndexObservation, error) {
	var wire struct {
		Value []IndexObservation `json:"indexB1"`
	}
	err := c.getJSON(ctx, "Index/GetIndexB1LastDay", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "indexB1")
	}, code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// IndexLevels returns the latest index observations for a market flow.
func (c *Client) IndexLevels(ctx context.Context, flow Flow) ([]IndexObservation, error) {
	var wire struct {
		Value []IndexObservation `json:"indexB1"`
	}
	err := c.getJSON(ctx, "Index/GetIndexB1LastAll/All", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "indexB1")
	}, flow)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// IndexContributions returns instrument effects on an index for a session.
func (c *Client) IndexContributions(ctx context.Context, date IndexEffectDate, flow Flow, top Limit) ([]IndexContribution, error) {
	var wire struct {
		Value []IndexContribution `json:"instEffect"`
	}
	err := c.getJSON(ctx, "Index/GetInstEffect", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "instEffect")
	}, date, flow, nonnegative(top))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// IndexConstituents returns members and recent price observations.
func (c *Client) IndexConstituents(ctx context.Context, code InsCode) (RelatedQuotes, error) {
	var wire struct {
		Quotes  []Quote           `json:"indexCompany"`
		History []ClosingSnapshot `json:"relatedCompanyThirtyDayHistory"`
	}
	err := c.getJSON(ctx, "ClosingPrice/GetIndexCompany", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Quotes != nil, "indexCompany")
	}, code)
	if err != nil {
		return RelatedQuotes{}, err
	}
	return RelatedQuotes{Quotes: wire.Quotes, RecentPrices: wire.History}, nil
}

// SectorCompanies returns companies in one sector and their recent price observations.
func (c *Client) SectorCompanies(ctx context.Context, sector SectorCode) (RelatedQuotes, error) {
	var wire struct {
		Quotes  []Quote           `json:"relatedCompany"`
		History []ClosingSnapshot `json:"relatedCompanyThirtyDayHistory"`
	}
	err := c.getJSON(ctx, "ClosingPrice/GetRelatedCompany", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Quotes != nil, "relatedCompany")
	}, textPart(sector))
	if err != nil {
		return RelatedQuotes{}, err
	}
	return RelatedQuotes{Quotes: wire.Quotes, RecentPrices: wire.History}, nil
}
