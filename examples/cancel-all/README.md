# cancel-all

Request all open orders and cancel them. Useful as a quick "flatten" or emergency stop for paper trading.

## Usage

```bash
go run ./examples/cancel-all
go run ./examples/cancel-all -confirm
```

> **Warning:** This will cancel ALL open orders on ALL connected clients.

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-confirm` | `false` | Skip confirmation prompt |

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `IBGO_HOST` | `127.0.0.1` | Gateway/TWS host |
| `IBGO_PORT` | `4002` | Gateway/TWS port |

## What It Demonstrates

- Requesting all open orders with `ReqAllOpenOrders`
- Collecting open order events from the `Orders()` channel until `Done`
- Cancelling orders with `CancelOrder`
- Interactive confirmation prompt
- Waiting for cancellation acknowledgements

## Example Output

```
found 3 open orders:
  order 1  AAPL LMT BUY 100 @ 150.00
  order 2  MSFT LMT BUY  50 @ 300.00
  order 3  TSLA LMT SELL 25 @ 500.00

cancel all 3 orders? [y/N] y
cancelled order 1
cancelled order 2
cancelled order 3
all orders cancelled
```