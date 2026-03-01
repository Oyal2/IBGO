# account

Subscribe to account value updates and display key portfolio metrics in real time.

## Usage

```bash
go run ./examples/account                       # auto-resolves single account
go run ./examples/account -account DU12345       # explicit account (FA users)
go run ./examples/account -all -duration 30s
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-account` | `""` (auto) | Account code (e.g., DU12345); auto-resolved for single-account users |
| `-all` | `false` | Show all account values, not just key metrics |
| `-duration` | `10s` | How long to collect updates |

## What It Demonstrates

- Auto-resolving account from `ManagedAccounts()` (single-account users)
- Subscribing to account updates with `ReqAccountUpdates`
- Reading account events from the `Account()` channel
- Filtering for key metrics (NetLiquidation, BuyingPower, etc.)
- Time-limited collection with context deadline

## Example Output

```
managed accounts: [DU12345]
subscribing to account updates (account="")...

--- Account: DU12345 ---
NetLiquidation      100,234.56  USD
GrossPositionValue   85,420.00  USD
BuyingPower         200,469.12  USD
AvailableFunds       50,234.56  USD
MaintMarginReq       42,710.00  USD
```