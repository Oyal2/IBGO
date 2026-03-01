# historical

Request OHLCV bars for a symbol and print them as a table.

## Usage

```bash
go run ./examples/historical
go run ./examples/historical -symbol MSFT -bar "1 hour" -duration "3 D"
go run ./examples/historical -symbol EUR -forex -bar "1 day" -duration "1 M"
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-symbol` | `AAPL` | Symbol to query |
| `-bar` | `1 day` | Bar size (`1 min`, `5 mins`, `1 hour`, `1 day`) |
| `-duration` | `1 M` | Duration (`60 S`, `1 D`, `1 W`, `1 M`, `1 Y`) |
| `-show` | `TRADES` | Data type (`TRADES`, `MIDPOINT`, `BID`, `ASK`) |
| `-rth` | `true` | Regular trading hours only |
| `-forex` | `false` | Treat symbol as forex pair (e.g., `EUR` for EUR.USD) |

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `IBGO_HOST` | `127.0.0.1` | Gateway/TWS host |
| `IBGO_PORT` | `4002` | Gateway/TWS port |

## What It Demonstrates

- Requesting historical data with `ReqHistoricalData`
- Collecting bars from the `Bars()` channel until `Done`
- Configuring bar size, duration, and data type
- Forex contract construction
- Tabular output formatting

## Example Output

```
Date                 Open     High     Low      Close    Volume   WAP      Count
2024-01-02           185.50   186.25   184.90   186.00   5234100  185.82   42310
2024-01-03           186.10   187.00   185.50   186.80   4812300  186.45   38200
```