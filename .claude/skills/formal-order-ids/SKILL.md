---
name: formal-order-ids
description: "Model check (TLA+) and real-client replay for order ID uniqueness in client/client.go: NextOrderID never returns the same ID twice. Use before and after changing NextOrderID, setNextOrderID, nextOrderID, ReqIDs, how PlaceOrder picks an ID, or how NextValidID messages are handled."
---

# Formal check: order IDs

**Property.** `NextOrderID` never returns the same ID twice in a client's life, reconnects included.

**Harm.** Two different orders go out under one ID. `PlaceOrder` with an ID already in use is a
request to modify that order, so the second order can change the first or be rejected against it.

**Status.** Holds at the sync commit. The bug this check found is under [History](#history).

## Does my change touch this?

Covered:

- `NextOrderID`, `setNextOrderID`, and the `nextOrderID` field in `client/client.go`
- `PlaceOrder` (where it draws an ID) and `ReqIDs` in `client/orders.go`
- `handleNextValidID` in `internal/dispatcher/dispatch.go` and `handleNextValidIDProto` in
  `internal/dispatcher/dispatch_proto_session.go`

Any new code that writes `nextOrderID` counts too. `setNextOrderID` is also covered by the
`formal-reconnect` skill, so run both checks after changing it.

Sync commit: `c6cb1ff`. The model was last confirmed to describe the code there. To see what has
changed since:

```bash
git diff c6cb1ff -- client/client.go client/orders.go internal/dispatcher/dispatch.go \
  internal/dispatcher/dispatch_proto_session.go
```

## Run it

```bash
formal/orderids/run.sh
```

It takes about 5 seconds and needs Java 8 or later and Go. The first run downloads TLC 1.7.4 into
the gitignored `formal/orderids/.tools/` and verifies its checksum.

| Exit | Meaning |
| --- | --- |
| 0 | Every line says `ok`. The property holds in the model and in the replay. |
| 1 | `FAIL` lines: the code breaks the property. The model's steps are listed. |
| 2 | A `WRONG` line, or a tool failure. The check itself is unsound, so fix it before trusting it. |

It runs two different things, and a change needs both:

- **The model**, `OrderIDs.tla`, covers every ordering but does not read `client.go`. After changing
  covered code, compare each changed step with the action whose comment names it, and update the
  action first.
- **The replay**, `replay/replay_test.go`, drives the real client through two known bad orderings
  against an in-memory gateway. It gives the same result every run, but covers only those two.

## When it fails

Walk the listed steps through the code. Each name is an action in `OrderIDs.tla`, and its comment
gives the code it stands for.

- **A step cannot happen in the code:** the model is wrong. Fix the model, not the property.
- **Every step can happen:** it is a bug. Report the steps and the harm. Never weaken
  `NoIDDrawnTwice` to get a pass.

## History

Until `217f52b`, `setNextOrderID` stored whatever ID the gateway sent, even one lower than IDs already
handed out. `NextOrderID` then returned those IDs again. Two ways it happened:

- **`ReqIDs` crossed an order.** Call `ReqIDs`, then place an order with ID 101. The gateway had
  answered `ReqIDs` before it saw that order, so its reply still said 100. The next order was 101 too.
- **A reconnect while an ID was held.** Draw 101 for later use, as the README does for bracket
  orders. The connection drops, and the gateway, which never saw 101, says 100 on the new one. The
  next draw was 101 again.

Now `setNextOrderID` only ever raises the counter. `CODE_MONOTONIC` in `run.sh` says which of the two
designs `client.go` follows, and the old one stays in the model to show that the check can fail.

The regression tests are in `client/orderid_test.go` and run in the normal suite.

## Changing the check

- **The code changed shape, but the promise did not:** update the matching actions from the code
  before rerunning, so the result cannot shape the update. Then break the new code on purpose,
  confirm the check fails, and undo the break.
- **The promise changed on purpose:** change `NoIDDrawnTwice`, and cite the evidence in the commit
  message.

Move the sync commit only after confirming that every action still matches the code.

## Not covered

- More than four draws, two `ReqIDs` calls, or two reconnects in one run
- IDs the caller makes up instead of drawing them from `NextOrderID`
- Two clients, or two processes, that share one IB client ID
- What a real IB Gateway does when it receives a duplicate ID
