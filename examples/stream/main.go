// Command stream subscribes to live market data for one or more symbols
// and prints ticks to stdout until interrupted.
//
// Usage:
//
//	go run ./examples/stream
//	go run ./examples/stream -symbols AAPL,MSFT,TSLA
//	IBGO_PORT=4002 go run ./examples/stream   # paper trading
//
// Requires IB Gateway or TWS running with API enabled.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/Oyal2/IBGO/client"
	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/event"
)

func main() {
	symbols := flag.String("symbols", "AAPL", "comma-separated stock symbols")
	flag.Parse()

	// Create client configured for paper trading (port 4002).
	c, err := client.New(
		client.WithPaperTrading(), // Default to paper port 4002.
	)
	if err != nil {
		log.Fatalf("client.New: %v", err)
	}

	// Connect with a context that will be cancelled on Ctrl+C.
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	fmt.Println("connecting to IB Gateway...")
	if err := c.Connect(ctx); err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer c.Disconnect()

	fmt.Printf("connected — server version %d\n", c.ServerVersion())

	// Subscribe to each symbol.
	reqIDs := make(map[int]string) // reqID → symbol

	for _, sym := range strings.Split(*symbols, ",") {
		sym = strings.TrimSpace(sym)
		if sym == "" {
			continue
		}
		con := contract.Stock(sym, "USD").WithExchange("SMART")
		reqID, err := c.SubscribeMarketData(ctx, con, "", false, false)
		if err != nil {
			log.Printf("subscribe %s: %v", sym, err)
			continue
		}
		reqIDs[reqID] = sym
		fmt.Printf("subscribed %s (reqID=%d)\n", sym, reqID)
	}

	if len(reqIDs) == 0 {
		log.Fatal("no subscriptions — exiting")
	}

	fmt.Println("streaming ticks... press Ctrl+C to stop")
	fmt.Println()

	//  loop — reads from all channels concurrently.
	for {
		select {
		case <-ctx.Done():
			fmt.Println("\nshutting down...")

			// Cancel all subscriptions.
			bg := context.Background()
			for reqID := range reqIDs {
				_ = c.CancelMarketData(bg, reqID)
			}
			return

		case tick, ok := <-c.Ticks():
			if !ok {
				return
			}
			sym := reqIDs[tick.ReqID]
			if sym == "" {
				sym = fmt.Sprintf("reqID=%d", tick.ReqID)
			}
			printTick(sym, tick)

		case errEvt, ok := <-c.Errors():
			if !ok {
				return
			}
			if errEvt.Severity == event.ErrorSeverityInfo {
				// Informational (farm connected, etc.) — skip noise.
				continue
			}
			fmt.Fprintf(os.Stderr, "ERROR  [%s] code=%d: %s\n",
				errEvt.Severity, errEvt.Code, errEvt.Message)

		case sys, ok := <-c.System():
			if !ok {
				return
			}
			fmt.Printf("SYSTEM [%s] %s\n", sys.Type, sys.Message)
		}
	}
}

func printTick(symbol string, t event.Tick) {
	switch {
	case t.Price != 0:
		fmt.Printf("%-6s  tick=%2d  price=%.4f\n", symbol, t.TickType, t.Price)
	case t.Size.Float64() != 0:
		fmt.Printf("%-6s  tick=%2d  size=%s\n", symbol, t.TickType, t.Size)
	case t.Value != "":
		fmt.Printf("%-6s  tick=%2d  value=%s\n", symbol, t.TickType, t.Value)
	}
}
