# contracts

Demonstrate contract lookups: full details for a specific contract, and symbol search for partial matches.

## Usage

```bash
go run ./examples/contracts
go run ./examples/contracts -symbol MSFT
go run ./examples/contracts -search "TSLA"
go run ./examples/contracts -conid 265598
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-symbol` | `AAPL` | Stock symbol for contract details |
| `-search` | | Search pattern for matching symbols |
| `-conid` | `0` | Look up by contract ID |

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `IBGO_HOST` | `127.0.0.1` | Gateway/TWS host |
| `IBGO_PORT` | `4002` | Gateway/TWS port |

## What It Demonstrates

- Requesting full contract details with `ReqContractDetails`
- Collecting contract results from the `Contracts()` channel until `Done`
- Symbol search with `ReqMatchingSymbols`
- Looking up contracts by ConID
- Displaying trading hours, valid exchanges, and min tick

## Example Output

```
--- Contract Details for AAPL ---
  ConID:           265598
  Symbol:          AAPL
  SecType:         STK
  Exchange:        SMART
  Currency:        USD
  LongName:        APPLE INC
  MinTick:         0.01
  ValidExchanges:  SMART,AMEX,NYSE,...
  TradingHours:    20240102:0400-20240102:2000;...
```