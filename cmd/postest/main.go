// postest connects to TWS on port 7496 and dumps all position and portfolio
// events for 30 seconds, then exits. Used to diagnose which IB API calls
// return data for this account configuration.
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Oyal2/IBGO/client"
)

func main() {
	c, err := client.New(
		client.WithGateway("127.0.0.1", 7496),
		client.WithClientID(5), // use a fresh ID unlikely to be in use
	)
	if err != nil {
		log.Fatalf("New: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fmt.Println("connecting to TWS 127.0.0.1:7496 ...")
	if err := c.Connect(ctx); err != nil {
		log.Fatalf("Connect: %v", err)
	}
	defer c.Disconnect()
	fmt.Printf("connected — accounts: %v\n", c.ManagedAccounts())

	// Send both request types.
	if err := c.ReqPositions(ctx); err != nil {
		fmt.Printf("ReqPositions error: %v\n", err)
	} else {
		fmt.Println("ReqPositions sent OK")
	}
	if err := c.ReqAccountUpdates(ctx, true, ""); err != nil {
		fmt.Printf("ReqAccountUpdates error: %v\n", err)
	} else {
		fmt.Println("ReqAccountUpdates sent OK")
	}

	fmt.Println("waiting 30s for events ...")
	deadline := time.After(30 * time.Second)
	for {
		select {
		case <-deadline:
			fmt.Println("done — no more events")
			return
		case pos, ok := <-c.Positions():
			if !ok {
				fmt.Println("Positions channel closed")
				return
			}
			if pos.Done {
				fmt.Printf("[Positions] DONE (positionEnd received)\n")
			} else {
				fmt.Printf("[Positions] %s %s qty=%s avgcost=%.2f acct=%s\n",
					pos.Symbol, pos.SecType, pos.Quantity, pos.AvgCost, pos.Account)
			}
		case p, ok := <-c.Portfolio():
			if !ok {
				fmt.Println("Portfolio channel closed")
				return
			}
			fmt.Printf("[Portfolio] %s %s qty=%s mktval=%.2f acct=%s\n",
				p.Symbol, p.SecType, p.Quantity, p.MarketValue, p.Account)
		case acct, ok := <-c.Account():
			if !ok {
				fmt.Println("Account channel closed")
				return
			}
			if acct.Done {
				fmt.Printf("[Account] DONE (accountDownloadEnd received)\n")
			}
			// suppress the many key-value lines
		case e, ok := <-c.Errors():
			if !ok {
				return
			}
			fmt.Printf("[Error] code=%d msg=%s\n", e.Code, e.Message)
		}
	}
}
