// Command orders demonstrates the complete order lifecycle:
// place a limit order far from market, watch status updates, then cancel.
//
// Usage:
//
//	go run ./examples/orders
//	go run ./examples/orders -symbol MSFT -price 1.00 -qty 1
//
// WARNING: This places a real order on your paper trading account.
// The default price ($1.00) is far enough from market to avoid fills.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Oyal2/IBGO/client"
	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/event"
	"github.com/Oyal2/IBGO/order"
)

func main() {
	symbol := flag.String("symbol", "AAPL", "stock symbol")
	price := flag.Float64("price", 1.00, "limit price (far from market to avoid fill)")
	qty := flag.Float64("qty", 1, "order quantity")
	cancelAfter := flag.Duration("cancel-after", 5*time.Second, "cancel the order after this duration")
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

	con := contract.Stock(*symbol, "USD").WithExchange("SMART")

	// Build the order using the order package builder.
	o := order.Limit("BUY", *qty, *price).
		WithTif("DAY").
		WithOrderRef("ibgo-example")

	fmt.Printf("placing order: BUY %g %s @ $%.2f LMT\n", o.TotalQuantity, *symbol, o.LmtPrice)

	orderID, err := c.PlaceOrder(ctx, 0, con,
		o.Action, o.TotalQuantity, o.OrderType,
		o.LmtPrice, o.AuxPrice, o.Tif, o.Transmit)
	if err != nil {
		log.Fatalf("PlaceOrder: %v", err)
	}
	fmt.Printf("order placed — ID=%d\n", orderID)

	// Schedule cancellation.
	cancelTimer := time.AfterFunc(*cancelAfter, func() {
		fmt.Printf("\n--- cancelling order %d after %s ---\n", orderID, *cancelAfter)
		if err := c.CancelOrder(context.Background(), orderID); err != nil {
			fmt.Fprintf(os.Stderr, "CancelOrder: %v\n", err)
		}
	})
	defer cancelTimer.Stop()

	// Monitor order events.
	fmt.Println("\nmonitoring order events...")

	for {
		select {
		case <-ctx.Done():
			fmt.Println("\ninterrupted — cancelling order")
			_ = c.CancelOrder(context.Background(), orderID)
			return

		case evt, ok := <-c.Orders():
			if !ok {
				return
			}
			if evt.OrderID != orderID {
				continue
			}

			state := order.ParseState(evt.Status)
			fmt.Printf("  [%s] status=%s filled=%g remaining=%g avgPrice=%.2f\n",
				evt.Type, evt.Status, evt.Filled, evt.Remaining, evt.AvgFillPrice)

			// Exit on terminal state.
			if state.IsTerminal() {
				fmt.Printf("\norder reached terminal state: %s\n", state)
				return
			}

		case errEvt, ok := <-c.Errors():
			if !ok {
				return
			}
			if errEvt.ReqID == orderID || errEvt.ReqID == -1 {
				if errEvt.Severity >= event.ErrorSeverityError {
					fmt.Fprintf(os.Stderr, "ERROR code=%d: %s\n",
						errEvt.Code, errEvt.Message)
				}
			}
		}
	}
}
