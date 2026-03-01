// Command contracts demonstrates contract lookups: full details for a
// specific contract, and symbol search for partial matches.
//
// Usage:
//
//	go run ./examples/contracts
//	go run ./examples/contracts -symbol MSFT
//	go run ./examples/contracts -search "TSLA"
//	go run ./examples/contracts -conid 265598
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os/signal"
	"syscall"

	"github.com/Oyal2/IBGO/client"
	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/event"
)

func main() {
	symbol := flag.String("symbol", "AAPL", "stock symbol for contract details")
	search := flag.String("search", "", "search pattern for matching symbols")
	conID := flag.Int("conid", 0, "look up by contract ID")
	flag.Parse()

	// Create client configured for paper trading (port 4002).
	c, err := client.New(
		client.WithPaperTrading(), // Default to paper port 4002.
	)
	if err != nil {
		log.Fatalf("client.New: %v", err)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	fmt.Println("connecting...")
	if err := c.Connect(ctx); err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer c.Disconnect()

	if *search != "" {
		searchSymbols(ctx, c, *search)
		return
	}

	if *conID > 0 {
		lookupByConID(ctx, c, *conID)
		return
	}

	lookupStock(ctx, c, *symbol)
}

func lookupStock(ctx context.Context, c *client.Client, symbol string) {
	con := contract.Stock(symbol, "USD")

	fmt.Printf("requesting contract details for %s...\n\n", symbol)

	reqID, err := c.ReqContractDetails(ctx, con)
	if err != nil {
		log.Fatalf("ReqContractDetails: %v", err)
	}

	collectAndPrint(ctx, c, reqID)
}

func lookupByConID(ctx context.Context, c *client.Client, conID int) {
	con := contract.ByConID(conID)

	fmt.Printf("requesting contract details for conID=%d...\n\n", conID)

	reqID, err := c.ReqContractDetails(ctx, con)
	if err != nil {
		log.Fatalf("ReqContractDetails: %v", err)
	}

	collectAndPrint(ctx, c, reqID)
}

func searchSymbols(ctx context.Context, c *client.Client, pattern string) {
	fmt.Printf("searching for symbols matching %q...\n\n", pattern)

	reqID, err := c.ReqMatchingSymbols(ctx, pattern)
	if err != nil {
		log.Fatalf("ReqMatchingSymbols: %v", err)
	}

	collectAndPrint(ctx, c, reqID)
}

func collectAndPrint(ctx context.Context, c *client.Client, reqID int) {
	results := collectContracts(ctx, c, reqID)

	if len(results) == 0 {
		fmt.Println("no contracts found")
		return
	}

	for i, d := range results {
		if i > 0 {
			fmt.Println("---")
		}
		fmt.Printf("  Symbol:          %s\n", d.Symbol)
		fmt.Printf("  SecType:         %s\n", d.SecType)
		fmt.Printf("  ConID:           %d\n", d.ConID)
		fmt.Printf("  Exchange:        %s\n", d.Exchange)
		fmt.Printf("  Currency:        %s\n", d.Currency)
		fmt.Printf("  Long Name:       %s\n", d.LongName)
		fmt.Printf("  Local Symbol:    %s\n", d.LocalSymbol)
		fmt.Printf("  Trading Class:   %s\n", d.TradingClass)
		fmt.Printf("  Market Name:     %s\n", d.MarketName)
		fmt.Printf("  Min Tick:        %f\n", d.MinTick)
		fmt.Printf("  Valid Exchanges: %s\n", d.ValidExchanges)
		fmt.Printf("  Order Types:     %s\n", d.OrderTypes)
		fmt.Printf("  Time Zone:       %s\n", d.TimeZoneID)
	}

	fmt.Printf("\n%d contract(s) found\n", len(results))
}

func collectContracts(ctx context.Context, c *client.Client, reqID int) []event.ContractDetails {
	var results []event.ContractDetails

	for {
		select {
		case <-ctx.Done():
			return results

		case evt, ok := <-c.Contracts():
			if !ok {
				return results
			}
			if evt.ReqID != reqID {
				continue
			}
			if evt.Done {
				return results
			}
			results = append(results, evt)

		case errEvt, ok := <-c.Errors():
			if !ok {
				return results
			}
			if errEvt.ReqID == reqID {
				log.Fatalf("IB error: code=%d %s", errEvt.Code, errEvt.Message)
			}
		}
	}
}
