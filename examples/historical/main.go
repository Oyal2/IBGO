// Command historical requests OHLCV bars for a symbol and prints them
// as a table. Demonstrates ReqHistoricalData with various bar sizes.
//
// Usage:
//
//	go run ./examples/historical
//	go run ./examples/historical -symbol MSFT -bar "1 hour" -duration "3 D"
//	go run ./examples/historical -symbol EUR -forex -bar "1 day" -duration "1 M"
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"text/tabwriter"

	"github.com/Oyal2/IBGO/client"
	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/event"
)

func main() {
	symbol := flag.String("symbol", "AAPL", "symbol to query")
	barSize := flag.String("bar", "1 day", "bar size (e.g., 1 min, 5 mins, 1 hour, 1 day)")
	duration := flag.String("duration", "1 M", "duration (e.g., 60 S, 1 D, 1 W, 1 M, 1 Y)")
	whatToShow := flag.String("show", "TRADES", "data type (TRADES, MIDPOINT, BID, ASK)")
	rth := flag.Bool("rth", true, "regular trading hours only")
	forex := flag.Bool("forex", false, "treat symbol as forex pair (e.g., EUR for EUR.USD)")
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

	// Build contract.
	var con contract.Contract
	if *forex {
		con = contract.Forex(*symbol, "USD")
		if *whatToShow == "TRADES" {
			*whatToShow = "MIDPOINT" // Forex has no trades.
		}
	} else {
		con = contract.Stock(*symbol, "USD").WithExchange("SMART")
	}

	fmt.Printf("requesting %s %s bars for %s (%s)...\n\n",
		*barSize, *whatToShow, *symbol, *duration)

	reqID, err := c.ReqHistoricalData(ctx, con,
		"",          // endDateTime: "" = now
		*barSize,    // bar size
		*duration,   // duration
		*rth,        // useRTH
		*whatToShow, // whatToShow
		1,           // formatDate: 1 = human-readable
		false,       // keepUpToDate
	)
	if err != nil {
		log.Fatalf("ReqHistoricalData: %v", err)
	}

	ohlcvs := collectOHLCVs(ctx, c, reqID)

	if len(ohlcvs) == 0 {
		fmt.Println("no ohlcvs received")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	_, err = fmt.Fprintf(w, "DATE\tOPEN\tHIGH\tLOW\tCLOSE\tVOLUME\tWAP\tCOUNT\n")
	if err != nil {
		log.Fatalf("write header: %v", err)
	}
	_, err = fmt.Fprintf(w, "----\t----\t----\t---\t-----\t------\t---\t-----\n")
	if err != nil {
		log.Fatalf("write separator: %v", err)
	}

	for _, b := range ohlcvs {
		_, err = fmt.Fprintf(w, "%s\t%.2f\t%.2f\t%.2f\t%.2f\t%.0f\t%.2f\t%d\n",
			b.Date, b.Open, b.High, b.Low, b.Close, b.Volume, b.WAP, b.Count)
		if err != nil {
			log.Fatalf("write row: %v", err)
		}
	}
	err = w.Flush()
	if err != nil {
		log.Fatalf("flush: %v", err)
	}

	fmt.Printf("\n%d ohlcvs received\n", len(ohlcvs))
}

func collectOHLCVs(ctx context.Context, c *client.Client, reqID int) []event.OHLCV {
	var ohlcvs []event.OHLCV

	for {
		select {
		case <-ctx.Done():
			fmt.Println("\ninterrupted")
			return ohlcvs

		case bar, ok := <-c.Bars():
			if !ok {
				return ohlcvs
			}
			if bar.ReqID != reqID {
				continue
			}
			if bar.Done {
				return ohlcvs
			}
			ohlcvs = append(ohlcvs, bar.OHLCV)

		case errEvt, ok := <-c.Errors():
			if !ok {
				return ohlcvs
			}
			if errEvt.ReqID == reqID {
				log.Fatalf("IB error: code=%d %s", errEvt.Code, errEvt.Message)
			}
		}
	}
}
