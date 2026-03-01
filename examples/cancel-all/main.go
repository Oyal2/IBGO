// Command cancel-all requests all open orders and cancels them.
// Useful as a quick "flatten" or emergency stop for paper trading.
//
// Usage:
//
//	go run ./examples/cancel-all
//	go run ./examples/cancel-all -confirm    # skip confirmation prompt
//
// WARNING: This will cancel ALL open orders on ALL connected clients.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Oyal2/IBGO/client"
	"github.com/Oyal2/IBGO/event"
)

func main() {
	confirm := flag.Bool("confirm", false, "skip confirmation prompt")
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

	// Request all open orders across all client connections.
	fmt.Println("requesting all open orders...")

	if err := c.ReqAllOpenOrders(ctx); err != nil {
		log.Fatalf("ReqAllOpenOrders: %v", err)
	}

	fmt.Println()

	orderIDs, seen := collectOpenOrders(ctx, c)

	if len(orderIDs) == 0 {
		fmt.Println("\nno open orders found — nothing to cancel")
		return
	}

	fmt.Printf("\nfound %d open order(s)\n", len(orderIDs))

	// Confirmation.
	if !*confirm {
		fmt.Print("\ncancel all? [y/N] ")
		reader := bufio.NewReader(os.Stdin)
		answer, _ := reader.ReadString('\n')
		answer = strings.TrimSpace(strings.ToLower(answer))
		if answer != "y" && answer != "yes" {
			fmt.Println("aborted")
			return
		}
	}

	// Cancel each order.
	fmt.Println()
	cancelled := 0

	for _, id := range orderIDs {
		if err := c.CancelOrder(ctx, id); err != nil {
			fmt.Fprintf(os.Stderr, "  cancel order %d: %v\n", id, err)
			continue
		}
		fmt.Printf("  cancelled order %d\n", id)
		cancelled++
	}

	// Wait briefly for cancellation confirmations.
	fmt.Println()
	awaitCancellations(ctx, c, seen)

	fmt.Printf("\ndone — sent %d cancellation(s)\n", cancelled)
}

func collectOpenOrders(ctx context.Context, c *client.Client) ([]int, map[int]bool) {
	var orderIDs []int
	seen := make(map[int]bool)
	deadline := time.After(5 * time.Second)

	for {
		select {
		case evt, ok := <-c.Orders():
			if !ok {
				return orderIDs, seen
			}
			if evt.Type == event.OrderTypeOpened && !seen[evt.OrderID] {
				seen[evt.OrderID] = true
				orderIDs = append(orderIDs, evt.OrderID)
				fmt.Printf("  found: order ID=%d status=%s\n", evt.OrderID, evt.Status)
			}
		case <-deadline:
			return orderIDs, seen
		case <-ctx.Done():
			return orderIDs, seen
		}
	}
}

func awaitCancellations(ctx context.Context, c *client.Client, seen map[int]bool) {
	deadline := time.After(3 * time.Second)

	for {
		select {
		case evt, ok := <-c.Orders():
			if !ok {
				return
			}
			if seen[evt.OrderID] && evt.Type == event.OrderTypeCancelled {
				fmt.Printf("  confirmed: order %d cancelled\n", evt.OrderID)
			}
		case errEvt, ok := <-c.Errors():
			if !ok {
				return
			}
			if errEvt.Severity >= event.ErrorSeverityError {
				fmt.Fprintf(os.Stderr, "  error: code=%d %s\n",
					errEvt.Code, errEvt.Message)
			}
		case <-deadline:
			return
		case <-ctx.Done():
			return
		}
	}
}
