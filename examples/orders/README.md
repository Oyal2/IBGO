# orders

Demonstrate the complete order lifecycle: place a limit order far from market, watch status updates, then cancel.

## Usage

```bash
go run ./examples/orders
go run ./examples/orders -symbol MSFT -price 1.00 -qty 1
```

> **Warning:** This places a real order on your paper trading account. The default price ($1.00) is far enough from market to avoid fills.

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-symbol` | `AAPL` | Stock symbol |
| `-price` | `1.00` | Limit price (far from market to avoid fill) |
| `-qty` | `1` | Order quantity |
| `-cancel-after` | `5s` | Cancel the order after this duration |

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `IBGO_HOST` | `127.0.0.1` | Gateway/TWS host |
| `IBGO_PORT` | `4002` | Gateway/TWS port |

## What It Demonstrates

- Placing a limit buy order with `PlaceOrder`
- Monitoring order status events from the `Orders()` channel
- Automatic cancellation after a timeout with `CancelOrder`
- Order lifecycle: Submitted → Cancelled
- Using `NextOrderID` for order ID management

## Example Output

```
placed order 1  AAPL LMT BUY 1 @ 1.00
order 1  status=Submitted  filled=0  remaining=1
cancelling order 1 after 5s
order 1  status=Cancelled  filled=0  remaining=1
```