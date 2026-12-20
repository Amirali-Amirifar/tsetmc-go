package tsetmc

import (
	"context"
	"encoding/json"
)

// ETF returns the latest published subscription and redemption values for an ETF.
func (c *Client) ETF(ctx context.Context, code InsCode) (ETFObservation, error) {
	var wire struct {
		Value *ETFObservation `json:"etf"`
	}
	err := c.getJSON(ctx, "Fund/GetETFByInsCode", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "etf")
	}, code)
	if err != nil {
		return ETFObservation{}, err
	}
	return *wire.Value, nil
}

// Funds returns funds for an upstream category.
func (c *Client) Funds(ctx context.Context, kind FundKind) ([]Fund, error) {
	var wire struct {
		Value []Fund `json:"funds"`
	}
	err := c.getJSON(ctx, "Fund/GetFunds", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "funds")
	}, nonnegative(kind))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// FundDetail returns a fund profile and available historical NAV statistics.
func (c *Client) FundDetail(ctx context.Context, registration FundRegistration) (Fund, error) {
	var wire struct {
		Value *Fund `json:"fund"`
	}
	err := c.getJSON(ctx, "Fund/GetFundInDetail", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "fund")
	}, nonnegative(registration))
	if err != nil {
		return Fund{}, err
	}
	return *wire.Value, nil
}

// Shareholders returns the instrument's last published major shareholders.
func (c *Client) Shareholders(ctx context.Context, code InsCode) ([]ShareholderPosition, error) {
	var wire struct {
		Value []ShareholderPosition `json:"shareHolder"`
	}
	err := c.getJSON(ctx, "Shareholder/GetInstrumentShareHolderLast", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "shareHolder")
	}, code)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// ShareholdersOn returns the published holder snapshots for the requested date.
func (c *Client) ShareholdersOn(ctx context.Context, code InsCode, date Date) ([]ShareholderPosition, error) {
	var wire struct {
		Value []ShareholderPosition `json:"shareShareholder"`
	}
	err := c.getJSON(ctx, "Shareholder", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "shareShareholder")
	}, code, date)
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// ShareholderHistory returns one shareholder's published holdings over time.
func (c *Client) ShareholderHistory(ctx context.Context, code InsCode, holder ShareholderID, top Limit) ([]ShareholderPosition, error) {
	var wire struct {
		Value []ShareholderPosition `json:"shareHolder"`
	}
	err := c.getJSON(ctx, "Shareholder/GetShareHolderHistory", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "shareHolder")
	}, code, nonnegative(holder), nonnegative(top))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// ShareholderPortfolio returns the published instrument holdings for a shareholder.
func (c *Client) ShareholderPortfolio(ctx context.Context, holder ShareholderID) ([]PortfolioHolding, error) {
	var wire struct {
		Value []PortfolioHolding `json:"shareHolderShare"`
	}
	err := c.getJSON(ctx, "Shareholder/GetShareHolderCompanyList", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Value != nil, "shareHolderShare")
	}, nonnegative(holder))
	if err != nil {
		return nil, err
	}
	return wire.Value, nil
}

// ShareholderChanges returns the published dated major holder changes.
func (c *Client) ShareholderChanges(ctx context.Context, excelFormat bool) (ShareholderChanges, error) {
	var wire ShareholderChanges
	err := c.getJSON(ctx, "Shareholder/GetShareHolderChanges", "", func(decoder *json.Decoder) error {
		if err := decoder.Decode(&wire); err != nil {
			return err
		}
		return required(wire.Holders != nil, "shareHoldersChanges")
	}, boolPart(excelFormat))
	if err != nil {
		return ShareholderChanges{}, err
	}
	return wire, nil
}
