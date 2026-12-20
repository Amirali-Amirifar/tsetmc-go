package tsetmc

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEndpointContracts(t *testing.T) {
	ctx := context.Background()
	const (
		code  InsCode = "46348559193224090"
		day   Date    = 20261220
		limit Limit   = 5
	)
	check := func(name, path, body string, call func(*Client) (bool, error)) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodGet || r.URL.RequestURI() != path {
					t.Error(fmt.Errorf("request = %s %s, want GET %s", r.Method, r.URL.RequestURI(), path))
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				io.WriteString(w, body)
			}))
			defer server.Close()
			c, err := NewClient(Config{BaseURL: server.URL + "/api/", HTTPClient: server.Client()})
			if err != nil {
				t.Fatal(err)
			}
			ok, err := call(c)
			if err != nil || !ok {
				t.Fatalf("decoded = %t, error = %v", ok, err)
			}
		})
	}

	check("LatestOrderBookHistory", "/api/BestLimits/GetBestLimitsLastDayHistory/46348559193224090", `{"bestLimitsHistory":[{"idn":1,"dEven":20261220,"hEven":93105}]}`, func(c *Client) (bool, error) {
		got, err := c.LatestOrderBookHistory(ctx, code)
		return len(got) != 0, err
	})

	check("LatestClosingPriceHistory", "/api/ClosingPrice/GetClosingPriceLastDayHistory/46348559193224090", `{"closingPriceHistory":[{"id":1,"dEven":20261220,"hEven":93105}]}`, func(c *Client) (bool, error) {
		got, err := c.LatestClosingPriceHistory(ctx, code)
		return len(got) != 0, err
	})

	check("ChartSymbols", "/api/Instrument/GetInstrumentChartSymbolSearch/%D9%81%D9%88%D9%84%D8%A7%D8%AF/5", `{"instrumentSearch":[{"symbol":"fixture","full_name":46348559193224090,"description":"fixture"}]}`, func(c *Client) (bool, error) {
		got, err := c.ChartSymbols(ctx, "فولاد", limit)
		return len(got) != 0, err
	})

	check("TradeVolumes", "/api/Trade/GetTradeVolume/46348559193224090", `{"tradeVolume":[{"insCode":46348559193224090,"firstTradeTime":93105,"lastTradeTime":93105}]}`, func(c *Client) (bool, error) {
		got, err := c.TradeVolumes(ctx, code)
		return len(got) != 0, err
	})

	check("DailyPrices", "/api/ClosingPrice/GetClosingPriceDailyList/46348559193224090/5", `{"closingPriceDaily":[{"priceChange":7205759.01,"priceMin":7205759.01,"priceMax":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.DailyPrices(ctx, code, limit)
		return len(got) != 0, err
	})

	check("DailyPriceOn", "/api/ClosingPrice/GetClosingPriceDaily/46348559193224090/20261220", `{"closingPriceDaily":{"priceChange":7205759.01,"priceMin":7205759.01,"priceMax":7205759.01}}`, func(c *Client) (bool, error) {
		_, err := c.DailyPriceOn(ctx, code, day)
		return true, err
	})

	check("MarketDay", "/api/ClosingPrice/GetInstrmentsHistoryInDay/20261220", `{"closingPriceDailyHistoryWithInstDetails":[{"instrumentID":"IRO1FOLD0001","lVal18AFC":"فولاد","lVal30":"fixture"}]}`, func(c *Client) (bool, error) {
		got, err := c.MarketDay(ctx, day)
		return len(got) != 0, err
	})

	check("ChartPrices", "/api/ClosingPrice/GetChartData/46348559193224090/D", `{"closingPriceChartData":[{"dEven":1,"pDrCotVal":7205759.01,"qTotTran5J":1}]}`, func(c *Client) (bool, error) {
		got, err := c.ChartPrices(ctx, code, DailyResolution)
		return len(got) != 0, err
	})

	check("ClosingPriceHistory", "/api/ClosingPrice/GetClosingPriceHistory/46348559193224090/20261220", `{"closingPriceHistory":[{"id":1,"dEven":20261220,"hEven":93105}]}`, func(c *Client) (bool, error) {
		got, err := c.ClosingPriceHistory(ctx, code, day)
		return len(got) != 0, err
	})

	check("ClosingPriceInfo", "/api/ClosingPrice/GetClosingPriceInfo/46348559193224090", `{"closingPriceInfo":{"lastHEven":93105,"finalLastDate":20261220,"nvt":7205759.01}}`, func(c *Client) (bool, error) {
		_, err := c.ClosingPriceInfo(ctx, code)
		return true, err
	})

	check("InstrumentCalendar", "/api/ClosingPrice/GetInstrumentCalendar/46348559193224090", `{"instrumentCalendar":[{"dEven":20261220,"pClosing":7205759.01,"qTotTran5J":1}]}`, func(c *Client) (bool, error) {
		got, err := c.InstrumentCalendar(ctx, code)
		return len(got) != 0, err
	})

	check("LatestTrades", "/api/Trade/GetTrade/46348559193224090", `{"trade":[{"dEven":20261220,"nTran":1,"hEven":93105}]}`, func(c *Client) (bool, error) {
		got, err := c.LatestTrades(ctx, code)
		return len(got) != 0, err
	})

	check("TradeHistory", "/api/Trade/GetTradeHistory/46348559193224090/20261220/false", `{"tradeHistory":[{"dEven":20261220,"nTran":1,"hEven":93105}]}`, func(c *Client) (bool, error) {
		got, err := c.TradeHistory(ctx, code, day, IndividualTrades)
		return len(got) != 0, err
	})

	check("IntradayBars", "/api/Trade/GetTradeIntraDay/46348559193224090", `{"tradeIntraDay":[{"hEven":93105,"minPrice":7205759.01,"maxPrice":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.IntradayBars(ctx, code)
		return len(got) != 0, err
	})

	check("OrderBook", "/api/BestLimits/46348559193224090", `{"bestLimits":[{"number":1,"qTitMeDem":1,"zOrdMeDem":1}]}`, func(c *Client) (bool, error) {
		got, err := c.OrderBook(ctx, code)
		return len(got) != 0, err
	})

	check("OrderBookHistory", "/api/BestLimits/46348559193224090/20261220", `{"bestLimitsHistory":[{"idn":1,"dEven":20261220,"hEven":93105}]}`, func(c *Client) (bool, error) {
		got, err := c.OrderBookHistory(ctx, code, day)
		return len(got) != 0, err
	})

	check("ClientType", "/api/ClientType/GetClientType/46348559193224090/1/0", `{"clientType":{"buy_I_Volume":1,"buy_N_Volume":1,"buy_DDD_Volume":1}}`, func(c *Client) (bool, error) {
		_, err := c.ClientType(ctx, code, ClientTypeActivity, DefaultClientTypeScope)
		return true, err
	})

	check("MarketClientTypes", "/api/ClientType/GetClientTypeAll", `{"clientTypeAllDto":[{"buy_I_Volume":1,"buy_N_Volume":1,"buy_DDD_Volume":1}]}`, func(c *Client) (bool, error) {
		got, err := c.MarketClientTypes(ctx)
		return len(got) != 0, err
	})

	check("ClientTypeHistory", "/api/ClientType/GetClientTypeHistory/46348559193224090", `{"clientType":[{"recDate":20261220,"insCode":46348559193224090,"buy_I_Volume":1}]}`, func(c *Client) (bool, error) {
		got, err := c.ClientTypeHistory(ctx, code)
		return len(got) != 0, err
	})

	check("ClientTypeOn", "/api/ClientType/GetClientTypeHistory/46348559193224090/20261220", `{"clientType":{"recDate":20261220,"insCode":46348559193224090,"buy_I_Volume":1}}`, func(c *Client) (bool, error) {
		_, err := c.ClientTypeOn(ctx, code, day)
		return true, err
	})

	check("MarketWatch", "/api/ClosingPrice/GetMarketWatch?market=0&industrialGroup=&showTraded=false&withBestLimits=true&hEven=0&RefID=0", `{"marketwatch":[{"lva":"fixture","lvc":"fixture","eps":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.MarketWatch(ctx, MarketWatchOptions{WithBestLimits: true})
		return len(got) != 0, err
	})

	check("MarketValues", "/api/MarketData/GetMarketValueByFlow/1/5", `{"marketValue":[{"deven":20261220,"marketCap":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.MarketValues(ctx, TehranFlow, limit)
		return len(got) != 0, err
	})

	check("MarketInstrumentStatistics", "/api/MarketData/GetInstStatAll", `{"instrumentStatistic":[{"insCode":46348559193224090,"dataType":1,"dEven":20261220}]}`, func(c *Client) (bool, error) {
		got, err := c.MarketInstrumentStatistics(ctx)
		return len(got) != 0, err
	})

	check("MessagesOn", "/api/Msg/GetMsgByDevenAndLVal18AFC/2026-12-20/%D9%81%D9%88%D9%84%D8%A7%D8%AF", `{"msg":[{"tseMsgIdn":1,"dEven":20261220,"hEven":93105}]}`, func(c *Client) (bool, error) {
		got, err := c.MessagesOn(ctx, day, "فولاد")
		return len(got) != 0, err
	})

	check("InstrumentInfo", "/api/Instrument/GetInstrumentInfo/46348559193224090", `{"instrumentInfo":{"minWeek":7205759.01,"maxWeek":7205759.01,"minYear":7205759.01}}`, func(c *Client) (bool, error) {
		_, err := c.InstrumentInfo(ctx, code)
		return true, err
	})

	check("InstrumentIdentity", "/api/Instrument/GetInstrumentIdentity/46348559193224090", `{"instrumentIdentity":{"cValMne":"fixture","lVal18":"fixture","cSocCSAC":"fixture"}}`, func(c *Client) (bool, error) {
		_, err := c.InstrumentIdentity(ctx, code)
		return true, err
	})

	check("InstrumentOn", "/api/Instrument/GetInstrumentHistory/46348559193224090/20261220", `{"instrumentHistory":{"insCode":46348559193224090,"lVal30":"fixture","lVal18AFC":"فولاد"}}`, func(c *Client) (bool, error) {
		_, err := c.InstrumentOn(ctx, code, day)
		return true, err
	})

	check("SearchInstruments", "/api/Instrument/GetInstrumentSearch/%D9%81%D9%88%D9%84%D8%A7%D8%AF", `{"instrumentSearch":[{"insCode2":46348559193224090,"insCode3":46348559193224090,"insCode4":46348559193224090}]}`, func(c *Client) (bool, error) {
		got, err := c.SearchInstruments(ctx, "فولاد")
		return len(got) != 0, err
	})

	check("ShareChanges", "/api/Instrument/GetInstrumentShareChange/46348559193224090", `{"instrumentShareChange":[{"idn":1,"insCode":46348559193224090,"dEven":20261220}]}`, func(c *Client) (bool, error) {
		got, err := c.ShareChanges(ctx, code)
		return len(got) != 0, err
	})

	check("ShareChangesByFlow", "/api/Instrument/GetInstrumentShareChangeByFlow/1/5", `{"instrumentShareChange":[{"idn":1,"insCode":46348559193224090,"dEven":20261220}]}`, func(c *Client) (bool, error) {
		got, err := c.ShareChangesByFlow(ctx, TehranFlow, limit)
		return len(got) != 0, err
	})

	check("PriceAdjustments", "/api/ClosingPrice/GetPriceAdjustList/46348559193224090", `{"priceAdjust":[{"insCode":46348559193224090,"dEven":20261220,"pClosing":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.PriceAdjustments(ctx, code)
		return len(got) != 0, err
	})

	check("PriceAdjustmentsByFlow", "/api/ClosingPrice/GetPriceAdjustByFlow/1/5", `{"priceAdjust":[{"insCode":46348559193224090,"dEven":20261220,"pClosing":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.PriceAdjustmentsByFlow(ctx, TehranFlow, limit)
		return len(got) != 0, err
	})

	check("TradingStatesOn", "/api/MarketData/GetInstrumentState/46348559193224090/20261220", `{"instrumentState":[{"idn":1,"dEven":20261220,"hEven":93105}]}`, func(c *Client) (bool, error) {
		got, err := c.TradingStatesOn(ctx, code, day)
		return len(got) != 0, err
	})

	check("TradingStates", "/api/MarketData/GetInstrumentStateAll/46348559193224090", `{"instrumentState":[{"idn":1,"dEven":20261220,"hEven":93105}]}`, func(c *Client) (bool, error) {
		got, err := c.TradingStates(ctx, code)
		return len(got) != 0, err
	})

	check("RecentTradingStates", "/api/MarketData/GetInstrumentStateTop/5", `{"instrumentState":[{"idn":1,"dEven":20261220,"hEven":93105}]}`, func(c *Client) (bool, error) {
		got, err := c.RecentTradingStates(ctx, limit)
		return len(got) != 0, err
	})

	check("InstrumentStatistics", "/api/MarketData/GetInstrumentStatistic/46348559193224090", `{"instrumentStatistic":[{"insCode":46348559193224090,"dataType":1,"dEven":20261220}]}`, func(c *Client) (bool, error) {
		got, err := c.InstrumentStatistics(ctx, code)
		return len(got) != 0, err
	})

	check("PriceThresholds", "/api/MarketData/GetStaticThreshold/46348559193224090/20261220", `{"staticThreshold":[{"dEven":20261220,"hEven":93105,"psGelStaMax":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.PriceThresholds(ctx, code, day)
		return len(got) != 0, err
	})

	check("MarketOverview", "/api/MarketData/GetMarketOverview/1", `{"marketOverview":{"lastDataDEven":20261220,"lastDataHEven":93105,"indexLastValue":7205759.01}}`, func(c *Client) (bool, error) {
		_, err := c.MarketOverview(ctx, TehranFlow)
		return true, err
	})

	check("SectorSummaries", "/api/MarketData/GetSectorsSummary", `{"sectorSummeries":[{"cSecVal":"27","lSecVal":"fixture","c1":1}]}`, func(c *Client) (bool, error) {
		got, err := c.SectorSummaries(ctx)
		return len(got) != 0, err
	})

	check("TopSectors", "/api/MarketData/GetSectorTop/5", `{"sectorTop":[{"lVal30":"fixture","marketCap":7205759.01,"zTotTran":1}]}`, func(c *Client) (bool, error) {
		got, err := c.TopSectors(ctx, limit)
		return len(got) != 0, err
	})

	check("ContractBreakdown", "/api/MarketData/GetContractBreakDownByFlow/1", `{"contractBreakDown":[{"contractName":"fixture","zTotTran":1,"qTotCap":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.ContractBreakdown(ctx, TehranFlow)
		return len(got) != 0, err
	})

	check("TopTrades", "/api/ClosingPrice/GetTradeTop/PClosingTop/1/5", `{"tradeTop":[{"lastHEven":93105,"finalLastDate":20261220,"nvt":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.TopTrades(ctx, TopClosingPrices, TehranFlow, limit)
		return len(got) != 0, err
	})

	check("TopMarketCapitalizations", "/api/ClosingPrice/GetMarketCap/Top/1/5", `{"marketCap":[{"insCode":46348559193224090,"marketCapToday":7205759.01,"marketCapYesterday":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.TopMarketCapitalizations(ctx, TopCapitalizationChanges, TehranFlow, limit)
		return len(got) != 0, err
	})

	check("TopOrderBookLevels", "/api/BestLimits/GetBestLimitsTop/Buy/1/5", `{"bestLimitsTop":[{"insCode":46348559193224090,"val":7205759.01,"number":1}]}`, func(c *Client) (bool, error) {
		got, err := c.TopOrderBookLevels(ctx, TopBids, TehranFlow, limit)
		return len(got) != 0, err
	})

	check("Supervision", "/api/Supervision/GetSupervisionByInsCode/46348559193224090", `{"supervision":{"id":1,"underSupervision":1,"insertionDateTime":"fixture"}}`, func(c *Client) (bool, error) {
		_, err := c.Supervision(ctx, code)
		return true, err
	})

	check("SupervisionList", "/api/Supervision/GetSupervisionListBySourceID/1/3", `{"supervision":[{"id":1,"underSupervision":1,"insertionDateTime":"fixture"}]}`, func(c *Client) (bool, error) {
		got, err := c.SupervisionList(ctx, 1, 3)
		return len(got) != 0, err
	})

	check("InstrumentMessages", "/api/Msg/GetMsgByInsCode/46348559193224090", `{"msg":[{"tseMsgIdn":1,"dEven":20261220,"hEven":93105}]}`, func(c *Client) (bool, error) {
		got, err := c.InstrumentMessages(ctx, code)
		return len(got) != 0, err
	})

	check("MarketMessages", "/api/Msg/GetMsgByFlow/1/5", `{"msg":[{"tseMsgIdn":1,"dEven":20261220,"hEven":93105}]}`, func(c *Client) (bool, error) {
		got, err := c.MarketMessages(ctx, TehranFlow, limit)
		return len(got) != 0, err
	})

	check("ReferenceData", "/api/StaticData/GetStaticData", `{"staticData":[{"id":1,"code":1,"type":"fixture"}]}`, func(c *Client) (bool, error) {
		got, err := c.ReferenceData(ctx)
		return len(got) != 0, err
	})

	check("SelectedIndexLevels", "/api/Index/GetIndexB1LastAll/SelectedIndexes/1", `{"indexB1":[{"dEven":20261220,"hEven":93105,"xDrNivJIdx004":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.SelectedIndexLevels(ctx, TehranFlow)
		return len(got) != 0, err
	})

	check("IndexHistory", "/api/Index/GetIndexB2History/46348559193224090", `{"indexB2":[{"insCode":46348559193224090,"dEven":20261220,"xNivInuClMresIbs":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.IndexHistory(ctx, code)
		return len(got) != 0, err
	})

	check("IndexIntraday", "/api/Index/GetIndexB1LastDay/46348559193224090", `{"indexB1":[{"dEven":20261220,"hEven":93105,"xDrNivJIdx004":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.IndexIntraday(ctx, code)
		return len(got) != 0, err
	})

	check("IndexLevels", "/api/Index/GetIndexB1LastAll/All/1", `{"indexB1":[{"dEven":20261220,"hEven":93105,"xDrNivJIdx004":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.IndexLevels(ctx, TehranFlow)
		return len(got) != 0, err
	})

	check("IndexContributions", "/api/Index/GetInstEffect/20261220/1/5", `{"instEffect":[{"insCode":46348559193224090,"pClosing":7205759.01,"instEffectValue":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.IndexContributions(ctx, IndexEffectDate(day), TehranFlow, limit)
		return len(got) != 0, err
	})

	check("IndexConstituents", "/api/ClosingPrice/GetIndexCompany/46348559193224090", `{"indexCompany":[{"lastHEven":93105,"finalLastDate":20261220,"nvt":7205759.01}],"relatedCompanyThirtyDayHistory":[{"id":1,"dEven":20261220,"hEven":93105}]}`, func(c *Client) (bool, error) {
		got, err := c.IndexConstituents(ctx, code)
		return len(got.Quotes) != 0 && len(got.RecentPrices) != 0, err
	})

	check("SectorCompanies", "/api/ClosingPrice/GetRelatedCompany/27", `{"relatedCompany":[{"lastHEven":93105,"finalLastDate":20261220,"nvt":7205759.01}],"relatedCompanyThirtyDayHistory":[{"id":1,"dEven":20261220,"hEven":93105}]}`, func(c *Client) (bool, error) {
		got, err := c.SectorCompanies(ctx, "27")
		return len(got.Quotes) != 0 && len(got.RecentPrices) != 0, err
	})

	check("ETF", "/api/Fund/GetETFByInsCode/46348559193224090", `{"etf":{"insCode":46348559193224090,"deven":20261220,"hEven":93105}}`, func(c *Client) (bool, error) {
		_, err := c.ETF(ctx, code)
		return true, err
	})

	check("Funds", "/api/Fund/GetFunds/5", `{"funds":[{"regNo":1,"fundType":1,"fundSize":1}]}`, func(c *Client) (bool, error) {
		got, err := c.Funds(ctx, 5)
		return len(got) != 0, err
	})

	check("FundDetail", "/api/Fund/GetFundInDetail/1", `{"fund":{"regNo":1,"fundType":1,"fundSize":1}}`, func(c *Client) (bool, error) {
		_, err := c.FundDetail(ctx, 1)
		return true, err
	})

	check("Shareholders", "/api/Shareholder/GetInstrumentShareHolderLast/46348559193224090", `{"shareHolder":[{"shareHolderID":1,"cIsin":"IRO1FOLD0001","dEven":20261220}]}`, func(c *Client) (bool, error) {
		got, err := c.Shareholders(ctx, code)
		return len(got) != 0, err
	})

	check("ShareholdersOn", "/api/Shareholder/46348559193224090/20261220", `{"shareShareholder":[{"shareHolderID":1,"cIsin":"IRO1FOLD0001","dEven":20261220}]}`, func(c *Client) (bool, error) {
		got, err := c.ShareholdersOn(ctx, code, day)
		return len(got) != 0, err
	})

	check("ShareholderHistory", "/api/Shareholder/GetShareHolderHistory/46348559193224090/1460960/5", `{"shareHolder":[{"shareHolderID":1,"cIsin":"IRO1FOLD0001","dEven":20261220}]}`, func(c *Client) (bool, error) {
		got, err := c.ShareholderHistory(ctx, code, 1460960, limit)
		return len(got) != 0, err
	})

	check("ShareholderPortfolio", "/api/Shareholder/GetShareHolderCompanyList/1460960", `{"shareHolderShare":[{"numberOfShares":1,"perOfShares":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.ShareholderPortfolio(ctx, 1460960)
		return len(got) != 0, err
	})

	check("ShareholderChanges", "/api/Shareholder/GetShareHolderChanges/false", `{"shareHoldersChanges":[{"name":"holder","insList":[{"insCode":"46348559193224090","firstDay":12}]}],"dates":[20261220]}`, func(c *Client) (bool, error) {
		got, err := c.ShareholderChanges(ctx, false)
		return len(got.Holders) != 0 && len(got.Dates) != 0, err
	})

	check("FutureContract", "/api/Instrument/GetInstrumentFutureByCIsin/IRO4BTEJ1790", `{"instrumentFuture":{"id":1,"cisin":"IRO1FOLD0001","baseInstrumentCIsin":"IRO1FOLD0001"}}`, func(c *Client) (bool, error) {
		_, err := c.FutureContract(ctx, "IRO4BTEJ1790")
		return true, err
	})

	check("OptionContract", "/api/Instrument/GetInstrumentOptionByInstrumentID/IRO9IKCO6N71", `{"instrumentOption":{"insCode":46348559193224090,"instrumentID":"IRO1FOLD0001","buyOP":1}}`, func(c *Client) (bool, error) {
		_, err := c.OptionContract(ctx, "IRO9IKCO6N71")
		return true, err
	})

	check("DisclosureStatements", "/api/Codal/GetStatementContentByInsCode/6/6/1/46348559193224090", `{"statemetnContent":[{"title":"fixture","sentDateTime_Gregorian":"fixture","publishDateTime_Gregorian":"fixture"}]}`, func(c *Client) (bool, error) {
		got, err := c.DisclosureStatements(ctx, 6, 6, 1, code)
		return len(got) != 0, err
	})

	check("StaticContent", "/api/StaticData/GetStaticContent/AboutUs", `{"staticContent":[{"id":1,"code":"fixture","title":"fixture"}]}`, func(c *Client) (bool, error) {
		got, err := c.StaticContent(ctx, "AboutUs")
		return len(got) != 0, err
	})

	check("EnergyAuctionOrders", "/api/Energy/GetAuctionOrderById/34498/A", `{"auctionOrder":[{"orderCount":1,"orderPrice":7205759.01,"orderQuantity":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.EnergyAuctionOrders(ctx, 34498, AuctionBuy)
		return len(got) != 0, err
	})

	check("Options", "/api/Instrument/GetInstrumentOptionMarketWatch/1", `{"instrumentOptMarketWatch":[{"insCode_P":"fixture","insCode_C":"fixture","contractSize":1}]}`, func(c *Client) (bool, error) {
		got, err := c.Options(ctx, TehranFlow)
		return len(got) != 0, err
	})

	check("Futures", "/api/Instrument/GetInstrumentFutureMarketWatch/1", `{"instrumentFtMarketWatch":[{"insCode":46348559193224090,"lVal18AFC":"فولاد","lVal30":"fixture"}]}`, func(c *Client) (bool, error) {
		got, err := c.Futures(ctx, TehranFlow)
		return len(got) != 0, err
	})

	check("RecentDisclosures", "/api/Codal/GetPreparedData/5", `{"preparedData":[{"id":1,"symbol":"fixture","name":"fixture"}]}`, func(c *Client) (bool, error) {
		got, err := c.RecentDisclosures(ctx, limit)
		return len(got) != 0, err
	})

	check("InstrumentDisclosures", "/api/Codal/GetPreparedDataByInsCode/5/46348559193224090", `{"preparedData":[{"id":1,"symbol":"fixture","name":"fixture"}]}`, func(c *Client) (bool, error) {
		got, err := c.InstrumentDisclosures(ctx, limit, code)
		return len(got) != 0, err
	})

	check("DisclosurePublisher", "/api/Codal/GetCodalPublisherBySymbol/%D9%81%D9%88%D9%84%D8%A7%D8%AF", `{"codalPublisher":{"id":1,"symbol":"fixture","displaySymbol":"fixture"}}`, func(c *Client) (bool, error) {
		_, err := c.DisclosurePublisher(ctx, "فولاد")
		return true, err
	})

	check("DisclosureAttachmentsByRow", "/api/Codal/GetFileAttachmentByMainTableRowId/1", `{"fileAttachment":[{"id":1,"fileName":"fixture","fileExtension":"fixture"}]}`, func(c *Client) (bool, error) {
		got, err := c.DisclosureAttachmentsByRow(ctx, 1)
		return len(got) != 0, err
	})

	check("DisclosureAttachments", "/api/Codal/GetFileAttachmentByTracingNo/1583983", `{"fileAttachment":[{"id":1,"fileName":"fixture","fileExtension":"fixture"}]}`, func(c *Client) (bool, error) {
		got, err := c.DisclosureAttachments(ctx, "1583983")
		return len(got) != 0, err
	})

	check("EnergyAuction", "/api/Energy/GetAuctionById/34498", `{"auction":{"idn":1,"instrumentID":1,"auctionDesc":"fixture"}}`, func(c *Client) (bool, error) {
		_, err := c.EnergyAuction(ctx, 34498)
		return true, err
	})

	check("EnergyAuctions", "/api/Energy/GetGetAuctionListItemByType/ended/5/2", `{"auctionListItem":[{"idn":1,"instrumentID":1,"auctionDesc":"fixture"}]}`, func(c *Client) (bool, error) {
		got, err := c.EnergyAuctions(ctx, EndedAuctions, limit, 2)
		return len(got) != 0, err
	})

	check("EnergyAuctionTrades", "/api/Energy/GetAuctionTradeById/34498", `{"auctionTrade":[{"tradeDate":"fixture","tradedPrice":7205759.01,"tradedQuantity":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.EnergyAuctionTrades(ctx, 34498)
		return len(got) != 0, err
	})

	check("EnergyInstrumentTrades", "/api/Energy/GetInstrumentTradeByAuctionId/34498", `{"auctionTrade":[{"tradeDate":"fixture","tradedPrice":7205759.01,"tradedQuantity":7205759.01}]}`, func(c *Client) (bool, error) {
		got, err := c.EnergyInstrumentTrades(ctx, 34498)
		return len(got) != 0, err
	})

	check("EnergyOverview", "/api/Energy/GetAuctionOverview/1", `{"auctionOverview":{"totalCount":1,"totalValue":7205759.01,"mazadCount":1}}`, func(c *Client) (bool, error) {
		_, err := c.EnergyOverview(ctx, TehranFlow)
		return true, err
	})

	check("PowerOverview", "/api/Energy/GetPowerOverview/1", `{"powerOverview":{"totalCount":1,"totalValue":7205759.01,"mazadCount":1}}`, func(c *Client) (bool, error) {
		_, err := c.PowerOverview(ctx, TehranFlow)
		return true, err
	})

	check("TopPowerOrderBookLevels", "/api/BestLimits/GetBestLimitsTopPower/EnergyPowerSell/1/5/1", `{"bestLimitsTop":[{"insCode":46348559193224090,"val":7205759.01,"number":1}]}`, func(c *Client) (bool, error) {
		got, err := c.TopPowerOrderBookLevels(ctx, TopPowerAsks, TehranFlow, limit, 1)
		return len(got) != 0, err
	})

	check("LearningTopics", "/api/Learning/GetLearningTopics", `{"learningTopics":[{"learningTopicID":1,"type":1,"title":"fixture"}]}`, func(c *Client) (bool, error) {
		got, err := c.LearningTopics(ctx)
		return len(got) != 0, err
	})

	check("GroupedTradeHistory", "/api/Trade/GetTradeHistory/46348559193224090/20261220/true", `{"tradeHistory":[{"nTran":2,"hEven":93010,"qTitTran":100,"canceled":1}]}`, func(c *Client) (bool, error) {
		got, err := c.TradeHistory(ctx, code, day, GroupedTrades)
		return len(got) != 0, err
	})

	check("MarketPriceBatch", "/api/ClosingPrice/GetClosingPriceDailyAllInst", `{"closingPriceDailyAllInst":[{"pClosing":1230,"offset":0,"dEven":20261220}]}`, func(c *Client) (bool, error) {
		got, err := c.MarketPriceBatch(ctx)
		return len(got) != 0, err
	})

	check("DailyPricesCSV", "/api/ClosingPrice/GetClosingPriceDailyListCSV/46348559193224090/0", `<TICKER>,<DTYYYYMMDD>,<FIRST>
0,20261220,1234
`, func(c *Client) (bool, error) {
		got, err := c.DailyPricesCSV(ctx, code)
		return len(got) != 0, err
	})

	check("MarketMap", "/api/ClosingPrice/GetMarketMap?market=TseStock-OtcStock-&size=1920&sector=0&typeSelected=1&hEven=0", `[{"insCode":46348559193224090,"dEven":20261220,"marketCap":9000000000000001}]`, func(c *Client) (bool, error) {
		got, err := c.MarketMap(ctx, MarketMapOptions{})
		return len(got) != 0, err
	})

	check("DailyPricesCSVWithPrefix", "/api/ClosingPrice/GetClosingPriceDailyListCSV/46348559193224090/FOLD", `<TICKER>,<DTYYYYMMDD>,<FIRST>
FOLD,20261220,1234
`, func(c *Client) (bool, error) {
		got, err := c.DailyPricesCSVWithPrefix(ctx, code, "FOLD")
		return len(got) != 0, err
	})

	check("OptionsCSV", "/api/Instrument/GetInstrumentOptionMarketWatchCSV/0", `<نماد>,<حجم>
نماد,12
`, func(c *Client) (bool, error) {
		got, err := c.OptionsCSV(ctx, AllFlows)
		return len(got) != 0, err
	})

	check("FuturesCSV", "/api/Instrument/GetInstrumentFutureMarketWatchCSV/0", `<نماد>,<حجم معامله>
نماد,12
`, func(c *Client) (bool, error) {
		got, err := c.FuturesCSV(ctx, AllFlows)
		return len(got) != 0, err
	})

	check("IntradayBarsCSV", "/api/Trade/GetTradeIntraDayCSV/46348559193224090/2/FOLD", `زمان,قیمت
09:02,6140
`, func(c *Client) (bool, error) {
		got, err := c.IntradayBarsCSV(ctx, code, TwoMinuteIntraday, "FOLD")
		return len(got) != 0, err
	})

	check("DownloadDisclosure", "/api/Codal/GetContentFileByTracingNo/1653707/1", `%PDF-1.6
`, func(c *Client) (bool, error) {
		got, err := c.DownloadDisclosure(ctx, "1653707", DisclosurePDF)
		return len(got.Data) != 0, err
	})

	check("DownloadDisclosureAttachment", "/api/Codal/GetAttachmentContentFileByTracingNoAndRowOrder/1653707/1", `%PDF-1.6
`, func(c *Client) (bool, error) {
		got, err := c.DownloadDisclosureAttachment(ctx, "1653707", 1)
		return len(got.Data) != 0, err
	})

	check("ServerTime", "/api/StaticData/GetTime", `12/20/2026 19:17:19`, func(c *Client) (bool, error) {
		got, err := c.ServerTime(ctx)
		return !got.IsZero(), err
	})
}
