# positions

Request and display all current portfolio positions across all accounts.

## Usage

```bash
go run ./examples/positions
```

## Flags

None.

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `IBGO_HOST` | `127.0.0.1` | Gateway/TWS host |
| `IBGO_PORT` | `4002` | Gateway/TWS port |

## What It Demonstrates

- Requesting all positions with `ReqPositions`
- Collecting position events from the `Positions()` channel until `Done`
- Displaying account, symbol, quantity, and average cost
- Handling the `PositionEnd` sentinel

## Example Output

```
Account     Symbol    SecType   Exchange  Currency  Quantity  AvgCost
DU12345     AAPL      STK       NASDAQ    USD          100    185.50
DU12345     MSFT      STK       NASDAQ    USD           50    378.20
DU12345     EUR        CASH     IDEALPRO  USD        10000      1.09

3 positions
```