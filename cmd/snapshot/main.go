// cmd/snapshot/main.go
//
// Outputs a compact JSON market snapshot: live positions with P&L,
// account summary, and watchlist prices.
//
// PREREQUISITE — fix one bug in internal/protocol/messagesout.go first:
//
//	In EncodeReqMarketData, find the deltaNeutralContract line and change:
//	  e.String("") // deltaNeutralContract (empty = none)   ← WRONG
//	To:
//	  e.Bool(false) // deltaNeutralContract present = false ← CORRECT
//	Without this fix IB rejects the market data request with code=320
//	and closes the TCP connection (EOF).
//
// Usage:
//
//	go run ./cmd/snapshot              # IB Gateway live (port 4001)
//	go run ./cmd/snapshot -paper       # IB Gateway paper (port 4002)
//	go run ./cmd/snapshot -tws         # TWS live (port 7496)
//	go run ./cmd/snapshot -tws -paper  # TWS paper (port 7497)
//	go run ./cmd/snapshot -tws | pbcopy   # macOS clipboard
//	go run ./cmd/snapshot -tws | clip     # Windows clipboard
package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/Oyal2/IBGO/client"
	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/event"
)

// ─── Output types ─────────────────────────────────────────────────────────────

// Pos is a single portfolio position with live market data and P&L.
// Avg and Last are per-share (IB convention); MktVal is total.
type Pos struct {
	Sym    string  `json:"sym"`
	Type   string  `json:"type"`            // STK, OPT, FUT, FOP, CASH
	Right  string  `json:"right,omitempty"` // C or P (options only)
	Strike float64 `json:"strike,omitempty"`
	Exp    string  `json:"exp,omitempty"` // YYYYMMDD or YYYYMM
	Qty    float64 `json:"qty"`
	Avg    float64 `json:"avg"`     // average cost per share/unit
	Last   float64 `json:"last"`    // last market price
	MktVal float64 `json:"mkt_val"` // total market value
	UPNL   float64 `json:"upnl"`    // unrealized P&L
}

// Quote is a single watchlist price.
type Quote struct {
	Sym  string  `json:"sym"`
	Desc string  `json:"desc"`
	Last float64 `json:"last"`
	Prev float64 `json:"prev,omitempty"` // previous close (Δ% = (last-prev)/prev*100)
	Bid  float64 `json:"bid,omitempty"`
	Ask  float64 `json:"ask,omitempty"`
}

// Snap is the top-level output struct.
type Snap struct {
	Ts          string  `json:"ts"`
	NetLiq      float64 `json:"net_liq"`
	BuyingPower float64 `json:"buying_power"`
	Positions   []Pos   `json:"positions"`
	Watchlist   []Quote `json:"watchlist"`
}

// ─── Watchlist ─────────────────────────────────────────────────────────────────

type watchItem struct {
	desc string
	con  contract.Contract
}

func buildWatchlist() []watchItem {
	return []watchItem{
		// ── Fertilizer equities ──────────────────────────────────────────────
		{"MOS", contract.Stock("MOS", "USD").WithExchange("SMART")},
		{"CF", contract.Stock("CF", "USD").WithExchange("SMART")},
		{"NTR", contract.Stock("NTR", "USD").WithExchange("SMART")},
		// ── Ag/commodity ETFs ────────────────────────────────────────────────
		{"WEAT", contract.Stock("WEAT", "USD").WithExchange("SMART")},
		{"CANE", contract.Stock("CANE", "USD").WithExchange("SMART")},
		{"DBA", contract.Stock("DBA", "USD").WithExchange("SMART")},
		{"JETS", contract.Stock("JETS", "USD").WithExchange("SMART")},
		// ── Grain futures ────────────────────────────────────────────────────
		{"KE Jul26", contract.Future("KE", "202607", "CBOT", "USD")},
		{"ZW Jul26", contract.Future("ZW", "202607", "CBOT", "USD")},
		{"ZC Jul26", contract.Future("ZC", "202607", "CBOT", "USD")},
		{"ZCZ26", contract.Future("ZC", "202612", "CBOT", "USD")},
		// ── Sugar ────────────────────────────────────────────────────────────
		{"SB Jul26", contract.Future("SB", "202607", "NYBOT", "USD")},
		// ── Energy ───────────────────────────────────────────────────────────
		{"CL Jun26", contract.Future("CL", "202606", "NYMEX", "USD")},
		{"NG Jun26", contract.Future("NG", "202606", "NYMEX", "USD")},
		// ── Livestock ────────────────────────────────────────────────────────
		{"LE Jun26", contract.Future("LE", "202606", "CME", "USD")},
	}
}

// ─── Main ──────────────────────────────────────────────────────────────────────

func main() {
	paper := flag.Bool("paper", false, "paper trading: Gateway 4002 or (with -tws) TWS 7497")
	tws := flag.Bool("tws", false, "connect to TWS (port 7496) instead of IB Gateway (4001)")
	timeout := flag.Duration("timeout", 8*time.Second, "data collection timeout per step")
	flag.Parse()

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	var opts []client.Option
	if *tws {
		opts = append(opts, client.WithTWS())
	}
	if *paper {
		opts = append(opts, client.WithPaperTrading())
	}

	c, err := client.New(opts...)
	if err != nil {
		log.Fatalf("client.New: %v", err)
	}
	if err := c.Connect(ctx); err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer c.Disconnect()

	// Drain IB error channel in background.
	// Without this the buffer fills up and blocks the dispatcher.
	// Info-level messages (2104/2106/2158/2100) are suppressed — only
	// real errors are logged to stderr.
	go drainErrors(c)

	snap := &Snap{Ts: time.Now().Format(time.RFC3339)}

	// Step 1: Positions with live P&L.
	// ReqAccountUpdates triggers Portfolio events (per-position MktVal/UPNL)
	// and Account key-value events (NetLiq, BuyingPower).
	// Account.Done=true = end of initial data burst.
	posMap, netLiq, bp := collectPortfolio(ctx, c, *timeout)
	snap.NetLiq = netLiq
	snap.BuyingPower = bp

	// Step 2: Contract details (Strike/Right/Expiry) from ReqPositions.
	// Portfolio events drop these fields; join by ConID.
	details := collectContractDetails(ctx, c, *timeout)
	for conID, pos := range posMap {
		if d, ok := details[conID]; ok {
			pos.Right = d.right
			pos.Strike = d.strike
			pos.Exp = d.exp
		}
		snap.Positions = append(snap.Positions, pos)
	}

	// Step 3: Watchlist market data.
	snap.Watchlist = collectWatchlist(ctx, c, buildWatchlist(), *timeout)

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(snap); err != nil {
		log.Fatalf("encode: %v", err)
	}
}

// ─── Collectors ────────────────────────────────────────────────────────────────

func collectPortfolio(ctx context.Context, c *client.Client, timeout time.Duration) (
	positions map[int]Pos, netLiq float64, buyingPower float64,
) {
	positions = make(map[int]Pos)

	if err := c.ReqAccountUpdates(ctx, true, ""); err != nil {
		log.Printf("ReqAccountUpdates: %v", err)
		return
	}

	deadline := time.After(timeout)
	done := false

	for !done {
		select {
		case p, ok := <-c.Portfolio():
			if !ok {
				done = true
				continue
			}
			positions[p.ConID] = Pos{
				Sym:    p.Symbol,
				Type:   p.SecType,
				Qty:    p.Quantity.Float64(),
				Avg:    p.AvgCost,
				Last:   p.MarketPrice,
				MktVal: p.MarketValue,
				UPNL:   p.UnrealizedPNL,
			}

		case a, ok := <-c.Account():
			if !ok {
				done = true
				continue
			}
			if a.Done {
				done = true
				continue
			}
			// IB sends each key once per currency; skip non-USD to avoid double-counting.
			if a.Currency != "USD" && a.Currency != "" {
				continue
			}
			v, _ := strconv.ParseFloat(a.Value, 64)
			switch a.Key {
			case "NetLiquidation":
				netLiq = v
			case "BuyingPower":
				buyingPower = v
			}

		case <-deadline:
			done = true
		case <-ctx.Done():
			done = true
		}
	}

	_ = c.ReqAccountUpdates(context.Background(), false, "")
	return
}

type contractDetail struct {
	right  string
	strike float64
	exp    string
}

func collectContractDetails(ctx context.Context, c *client.Client, timeout time.Duration) map[int]contractDetail {
	details := make(map[int]contractDetail)

	if err := c.ReqPositions(ctx); err != nil {
		log.Printf("ReqPositions: %v", err)
		return details
	}

	deadline := time.After(timeout)

	for {
		select {
		case pos, ok := <-c.Positions():
			if !ok {
				return details
			}
			if pos.Done {
				return details
			}
			details[pos.ConID] = contractDetail{
				right:  pos.Right,
				strike: pos.Strike,
				exp:    pos.LastTradeDateOrContractMonth,
			}
		case <-deadline:
			return details
		case <-ctx.Done():
			return details
		}
	}
}

// collectWatchlist requests historical 1-minute bars (last session) for each
// watchlist item and uses the final bar's Close as the current price.
// Works at any time of day: during market hours it's at most 1 minute stale;
// after hours it returns the last traded price before the close.
func collectWatchlist(ctx context.Context, c *client.Client, items []watchItem, timeout time.Duration) []Quote {
	quotes := make([]Quote, len(items))
	reqToIdx := make(map[int]int, len(items))
	lastClose := make(map[int]float64) // reqID -> most recent bar close

	for i, item := range items {
		quotes[i] = Quote{Sym: item.con.Symbol, Desc: item.desc}
		reqID, err := c.ReqHistoricalData(ctx, item.con,
			"",       // endDateTime: empty = up to now
			"1 min",  // barSize
			"3600 S", // duration: last hour of available data
			false,    // useRTH: false = include extended/overnight hours
			"TRADES", // whatToShow
			1,        // formatDate: human-readable string
			false,    // keepUpToDate: false = one-shot snapshot
		)
		if err != nil {
			log.Printf("historical %s: %v", item.desc, err)
			continue
		}
		reqToIdx[reqID] = i
	}

	pending := len(reqToIdx)
	if pending == 0 {
		return quotes
	}

	deadline := time.After(timeout)

	for pending > 0 {
		select {
		case bar, ok := <-c.Bars():
			if !ok {
				return quotes
			}
			idx, found := reqToIdx[bar.ReqID]
			if !found {
				continue
			}
			if bar.Done {
				// All bars for this request received; use last bar's close.
				if price, ok := lastClose[bar.ReqID]; ok {
					quotes[idx].Last = price
				}
				pending--
			} else if bar.Close > 0 {
				lastClose[bar.ReqID] = bar.Close
			}
		case <-deadline:
			// Flush whatever we have before returning.
			for reqID, idx := range reqToIdx {
				if price, ok := lastClose[reqID]; ok && quotes[idx].Last == 0 {
					quotes[idx].Last = price
				}
			}
			return quotes
		case <-ctx.Done():
			return quotes
		}
	}
	return quotes
}

// drainErrors consumes the Errors channel continuously.
// IB sends 10+ info messages on connect (2104/2106/2158).
// If these are not drained, the channel buffer fills and blocks the
// dispatcher goroutine — causing silent data loss downstream.
func drainErrors(c *client.Client) {
	for err := range c.Errors() {
		if err.Severity >= event.ErrorSeverityError {
			log.Printf("IB error %d: %s", err.Code, err.Message)
		}
	}
}
