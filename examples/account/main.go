// Command account subscribes to account value updates and displays
// key portfolio metrics in real time.
//
// Usage:
//
//	go run ./examples/account                       # auto-resolves single account
//	go run ./examples/account -account DU12345       # explicit account (FA users)
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/Oyal2/IBGO/client"
	"github.com/Oyal2/IBGO/event"
)

// Key account values we're interested in.
var interestingKeys = map[string]bool{
	"NetLiquidation":      true,
	"TotalCashValue":      true,
	"GrossPositionValue":  true,
	"BuyingPower":         true,
	"AvailableFunds":      true,
	"ExcessLiquidity":     true,
	"InitMarginReq":       true,
	"MaintMarginReq":      true,
	"UnrealizedPnL":       true,
	"RealizedPnL":         true,
	"Cushion":             true,
	"FullInitMarginReq":   true,
	"FullMaintMarginReq":  true,
	"FullAvailableFunds":  true,
	"FullExcessLiquidity": true,
}

func main() {
	account := flag.String("account", "", "account code (e.g., DU12345); auto-resolved for single-account users")
	showAll := flag.Bool("all", false, "show all account values, not just key metrics")
	duration := flag.Duration("duration", 10*time.Second, "how long to collect updates")
	flag.Parse()

	c, err := client.New(client.WithPaperTrading())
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

	fmt.Printf("managed accounts: %v\n", c.ManagedAccounts())
	fmt.Printf("subscribing to account updates (account=%q)...\n\n", *account)

	if err := c.ReqAccountUpdates(ctx, true, *account); err != nil {
		log.Fatalf("ReqAccountUpdates: %v", err)
	}

	values := collectAccountValues(ctx, c, *duration)

	// Unsubscribe.
	_ = c.ReqAccountUpdates(context.Background(), false, *account)

	if len(values) == 0 {
		fmt.Println("no account values received")
		return
	}

	// Sort keys for stable output.
	var keys []string
	for k := range values {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Print.
	fmt.Println("Account Summary")
	fmt.Println(strings.Repeat("=", 60))

	for _, k := range keys {
		v := values[k]

		// Filter to interesting keys unless -all is set.
		if !*showAll && !interestingKeys[v.Key] {
			continue
		}

		fmt.Printf("  %-30s %15s %s\n", k, v.Value, v.Currency)
	}

	if !*showAll {
		fmt.Printf("\n  (showing key metrics only — use -all for all %d values)\n", len(values))
	}
	fmt.Printf("\n  Account: %s\n", firstAccount(values))
}

func collectAccountValues(ctx context.Context, c *client.Client, d time.Duration) map[string]event.Account {
	values := make(map[string]event.Account)
	timer := time.After(d)

	for {
		select {
		case <-ctx.Done():
			return values

		case <-timer:
			return values

		case acct, ok := <-c.Account():
			if !ok {
				return values
			}
			mapKey := acct.Key
			if acct.Currency != "" && acct.Currency != "BASE" {
				mapKey = acct.Key + " (" + acct.Currency + ")"
			}
			values[mapKey] = acct

		case errEvt, ok := <-c.Errors():
			if !ok {
				return values
			}
			if errEvt.Severity >= event.ErrorSeverityError {
				fmt.Fprintf(os.Stderr, "ERROR code=%d: %s\n",
					errEvt.Code, errEvt.Message)
			}
		}
	}
}

func firstAccount(values map[string]event.Account) string {
	for _, v := range values {
		if v.Account != "" {
			return v.Account
		}
	}
	return "unknown"
}
