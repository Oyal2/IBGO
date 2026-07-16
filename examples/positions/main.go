// Command positions requests and displays all current portfolio positions
// across all accounts.
//
// Usage:
//
//	go run ./examples/positions
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"text/tabwriter"

	"github.com/Oyal2/IBGO/client"
)

type position struct {
	Account  string
	Symbol   string
	SecType  string
	Exchange string
	Currency string
	Quantity float64
	AvgCost  float64
}

func main() {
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

	fmt.Println("requesting positions...")

	if err := c.ReqPositions(ctx); err != nil {
		log.Fatalf("ReqPositions: %v", err)
	}

	positions := collectPositions(ctx, c)

	if len(positions) == 0 {
		fmt.Println("no positions found")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	_, err = fmt.Fprintf(w, "ACCOUNT\tSYMBOL\tTYPE\tEXCHANGE\tCCY\tQTY\tAVG COST\n")
	if err != nil {
		log.Fatalf("write header: %v", err)
	}
	_, err = fmt.Fprintf(w, "-------\t------\t----\t--------\t---\t---\t--------\n")
	if err != nil {
		log.Fatalf("write separator: %v", err)
	}

	for _, p := range positions {
		_, err = fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%.0f\t%.2f\n",
			p.Account, p.Symbol, p.SecType, p.Exchange,
			p.Currency, p.Quantity, p.AvgCost)
		if err != nil {
			log.Fatalf("write position: %v", err)
		}
	}
	err = w.Flush()
	if err != nil {
		log.Fatalf("flush: %v", err)
	}

	fmt.Printf("\n%d position(s)\n", len(positions))
}

func collectPositions(ctx context.Context, c *client.Client) []position {
	var positions []position

	for {
		select {
		case <-ctx.Done():
			return positions

		case pos, ok := <-c.Positions():
			if !ok {
				return positions
			}
			if pos.Done {
				return positions
			}
			positions = append(positions, position{
				Account:  pos.Account,
				Symbol:   pos.Symbol,
				SecType:  pos.SecType,
				Exchange: pos.Exchange,
				Currency: pos.Currency,
				Quantity: pos.Quantity.Float64(),
				AvgCost:  pos.AvgCost,
			})

		case errEvt, ok := <-c.Errors():
			if !ok {
				return positions
			}
			fmt.Fprintf(os.Stderr, "ERROR code=%d: %s\n", errEvt.Code, errEvt.Message)
		}
	}
}
