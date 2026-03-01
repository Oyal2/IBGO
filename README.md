# ibgo

A production-grade Go client for the Interactive Brokers TWS/Gateway API.

Channel-based, zero external dependencies, idiomatic Go.

## Features

- **Channel-based event delivery** — typed channels for ticks, orders, bars, positions, account data, errors, and system events
- **Zero external dependencies** — stdlib only (`net`, `log/slog`, `sync/atomic`, `context`)
- **Goroutine-safe** — dedicated read, write, and dispatch goroutines; all public methods are safe for concurrent use
- **Rate limiting** — built-in token bucket limiter (default 45 msg/s) prevents IB pacing violations
- **Functional options** — clean configuration with `With*` option functions
- **Config struct** — `Config.Build()` pattern (à la `go.uber.org/zap`) for data-driven configuration
- **Graceful shutdown** — context-based lifecycle, channels close on disconnect so `for range` consumers exit cleanly
- **Auto-reconnect** — optional exponential backoff reconnection
- **Dependency injection** — custom `Transporter` and `RateLimiter` interfaces for testing and TLS/Unix socket support
- **Builder pattern** — fluent constructors for contracts (`contract.Stock`, `contract.Option`, `contract.Future`) and orders (`order.Limit`, `order.Stop`, `order.Bracket`)

## Requirements

- Go 1.22+
- IB Gateway or TWS with API enabled (port 4001 live, 4002 paper)

## Install

```bash
go get github.com/Oyal2/IBGO
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "os/signal"
    "syscall"

    "github.com/Oyal2/IBGO/client"
    "github.com/Oyal2/IBGO/contract"
)

func main() {
    c, _ := client.New(client.WithPaperTrading())

    ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT)
    defer cancel()

    c.Connect(ctx)
    defer c.Disconnect()

    con := contract.Stock("AAPL", "USD").WithExchange("SMART")
    reqID, _ := c.SubscribeMarketData(ctx, con, "", false, false)

    for tick := range c.Ticks() {
        if tick.ReqID == reqID && tick.Price != 0 {
            fmt.Printf("AAPL tick=%d price=%.2f\n", tick.TickType, tick.Price)
        }
    }
}
```

## Configuration

### Functional Options

```go
c, err := client.New(
    client.WithGateway("10.0.0.1", 4001),
    client.WithClientID(1),
    client.WithRateLimit(40),
    client.WithAutoReconnect(true),
    client.WithReconnectBackoff(1*time.Second, 30*time.Second),
    client.WithConnectTimeout(10*time.Second),
    client.WithReadOnlyOrders(true),
    client.WithTickBufferSize(8192),
)
```

### Config Struct

For data-driven configuration (from files, flags, or your own env vars):

```go
cfg := client.DefaultConfig()
cfg.Host = "10.0.0.1"
cfg.Port = 4002
cfg.ClientID = 5

// Config sets data, Options add behavior — no overlap.
c, err := cfg.Build(client.WithLogger(myLogger))
```

### Account Discovery

IB sends the list of managed accounts during connect. Single-account users never need to specify an account — methods auto-resolve it:

```go
c.Connect(ctx)
fmt.Println(c.ManagedAccounts()) // ["DU12345"]

// Single account: auto-resolved — no account arg needed.
c.ReqAccountUpdates(ctx, true, "")

// Multi-account (FA): specify explicitly or get a clear error.
c.ReqAccountUpdates(ctx, true, "DU12345")
```

## Contracts

```go
// Stocks
aapl := contract.Stock("AAPL", "USD")
aapl = aapl.WithExchange("SMART").WithPrimaryExchange("NASDAQ")

// Options
call := contract.Option("AAPL", "20250321", 185.0, "C", "USD")

// Futures
es := contract.Future("ES", "202503", "CME", "USD")

// Forex
eur := contract.Forex("EUR", "USD")

// Index
spx := contract.Index("SPX", "CBOE", "USD")

// By contract ID
con := contract.ByConID(265598)
```

## Orders

### Simple Orders

```go
mkt  := order.Market("BUY", 100)
lmt  := order.Limit("BUY", 100, 150.00)
stp  := order.Stop("SELL", 100, 140.00)
slmt := order.StopLimit("SELL", 100, 140.00, 139.50)
ts   := order.TrailingStop("SELL", 100, 5.00)
moc  := order.MarketOnClose("BUY", 100)
adpt := order.Adaptive("BUY", 100, "Patient")
```

### Modifiers

```go
o := order.Limit("BUY", 100, 150.00).
    WithTif("GTC").
    WithOutsideRTH().
    WithAccount("DU12345").
    WithOrderRef("my-strategy-v2")
```

### Bracket Orders

```go
parentID := c.NextOrderID()
_ = c.NextOrderID() // reserve for take-profit
_ = c.NextOrderID() // reserve for stop-loss

parent, tp, sl := order.BracketLimit(parentID,
    "BUY", 100,
    150.00, // entry
    160.00, // take profit
    140.00, // stop loss
)

c.PlaceOrder(ctx, parent.OrderID, con, parent.Action, ...)
c.PlaceOrder(ctx, tp.OrderID, con, tp.Action, ...)
c.PlaceOrder(ctx, sl.OrderID, con, sl.Action, ...)
```

### Order State

```go
for evt := range c.Orders() {
    state := order.ParseState(evt.Status)
    if state.IsTerminal() {
        fmt.Printf("order %d done: %s\n", evt.OrderID, state)
    }
}
```

## Event Channels

All events are delivered on typed, read-only channels:

| Channel        | Type                          | Source                                   |
|----------------|-------------------------------|------------------------------------------|
| `Ticks()`      | `event.TickEvent`             | `SubscribeMarketData`                    |
| `Orders()`     | `event.OrderEvent`            | `PlaceOrder`, `ReqOpenOrders`            |
| `Bars()`       | `event.BarEvent`              | `ReqHistoricalData`, `SubscribeRealTimeBars` |
| `Errors()`     | `event.ErrorEvent`            | All requests (error + info messages)     |
| `Positions()`  | `event.PositionEvent`         | `ReqPositions`                           |
| `Account()`    | `event.AccountEvent`          | `ReqAccountUpdates`                      |
| `System()`     | `event.SystemEvent`           | Connection lifecycle, `ReqCurrentTime`   |
| `Contracts()`  | `event.ContractDetailsEvent`  | `ReqContractDetails`, `ReqMatchingSymbols` |

Channels are closed on `Disconnect()`, so `for range` loops exit cleanly.

## Historical Data

```go
reqID, _ := c.ReqHistoricalData(ctx, con,
    "",           // endDateTime ("" = now)
    "1 hour",     // barSize
    "5 D",        // duration
    true,         // useRTH
    "TRADES",     // whatToShow
    1,            // formatDate (1=human, 2=unix)
    false,        // keepUpToDate
)

for bar := range c.Bars() {
    if bar.ReqID == reqID {
        fmt.Printf("%s  O=%.2f H=%.2f L=%.2f C=%.2f\n",
            bar.Bar.Date, bar.Bar.Open, bar.Bar.High, bar.Bar.Low, bar.Bar.Close)
        if bar.Done {
            break
        }
    }
}
```

## Architecture

```
┌──────────────────────────────────────────────────────┐
│                      Client                          │
│                                                      │
│  Connect() ──► Transporter.Connect()                 │
│                    │                                 │
│                    ▼                                 │
│  ┌──────────┐  ┌──────────┐  ┌──────────────────┐   │
│  │ Read     │  │ Dispatch │  │ Rate Limiter      │   │
│  │ Goroutine│─►│ Goroutine│  │ (Token Bucket)    │   │
│  └──────────┘  └─────┬────┘  └────────┬─────────┘   │
│                      │                │              │
│                      ▼                │              │
│  ┌─────────────────────────────┐      │              │
│  │ Typed Channels              │      │              │
│  │ Ticks · Orders · Bars       │      │              │
│  │ Errors · Positions          │      │              │
│  │ Account · System · Contracts│      │              │
│  └─────────────────────────────┘      │              │
│                                       │              │
│  send() ──► limiter.Wait() ──► transport.Send()      │
│                                                      │
└──────────────────────────────────────────────────────┘
```

**Goroutine topology:**
- **Read goroutine** — reads framed messages from TCP, pushes to dispatch
- **Dispatch goroutine** — decodes messages, routes to typed channels
- **User goroutines** — consume from channels, call methods concurrently

## Make Targets

```
make                      # Run checks + build
make test                 # Run unit tests with -race
make test-cover           # Unit tests with coverage report
make test-integration     # Run integration tests (requires IB Gateway)
make lint                 # Run golangci-lint
make check                # Run go vet + gofmt check
make run-stream           # Run streaming example
make help                 # Show all targets
```

## Integration Tests

Integration tests run against a live IB Gateway/TWS paper trading instance:

```bash
# Start IB Gateway in paper trading mode (port 4002)

# Run all integration tests
make test-integration

# Override connection settings
IBGO_HOST=10.0.0.1 IBGO_PORT=4002 make test-integration

# Run a specific test
go test ./test/integration/... -tags=integration -run TestSubscribeMarketData_Stock -v
```

Integration tests are gated behind `//go:build integration` and never run during `go test ./...`.

## Design Decisions

- **Channels over callbacks** — Go's concurrency primitive; enables `select` multiplexing, `for range` consumption, and natural backpressure
- **Concrete event types** — events are data (structs), not behavior (interfaces); "accept interfaces, return structs"
- **Functional options** — extensible configuration without breaking changes
- **Internal packages** — `protocol`, `transport`, `dispatcher`, `ratelimit` are implementation details; the public API is `client`, `contract`, `order`, `event`
- **Value receivers on builders** — `contract.Stock("AAPL", "USD").WithExchange("SMART")` returns copies, originals are never mutated
- **Zero-value defaults** — `client.New()` with no options connects to `127.0.0.1:4001` with sensible defaults
- **Build-tagged integration tests** — never pollute `go test ./...`; require explicit opt-in

## Style

Follows the [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) and [Google Go Style Guide](https://google.github.io/styleguide/go/) conventions:

- No `goto`; labeled `break` for nested loops
- Enum constants prefixed with full type name (`ConnStateReady`, not `Ready`)
- Meaningful zero values
- `slog` for structured logging
- No underscores in filenames except `_test.go`

## License

MIT