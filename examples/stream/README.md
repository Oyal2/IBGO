# stream

Subscribe to live market data for one or more symbols and print ticks to stdout until interrupted.

## Usage

```bash
go run ./examples/stream
go run ./examples/stream -symbols AAPL,MSFT,TSLA
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-symbols` | `AAPL` | Comma-separated stock symbols |

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `IBGO_HOST` | `127.0.0.1` | Gateway/TWS host |
| `IBGO_PORT` | `4002` | Gateway/TWS port |

## What It Demonstrates

- Connecting to IB Gateway/TWS
- Subscribing to live market data with `ReqMktData`
- Reading tick events from the `Ticks()` channel
- Graceful shutdown on SIGINT/SIGTERM
- Multiple concurrent subscriptions

## Example Output

```
AAPL  last=189.84  bid=189.83  ask=189.85  vol=52341200
MSFT  last=378.91  bid=378.90  ask=378.92  vol=18220100
```