---
name: formal-reconnect
description: "Model check (TLA+) and real-client replay for connection recovery in client/client.go: a lost connection is never forgotten. Use before and after changing Connect, dispatchLoop, handleConnectionLost, reconnectLoop, releaseConnection, finishReconnect, waitForReady, setNextOrderID, setState, or how the transport reports a closed connection."
---

# Formal check: reconnect

**Property.** Once the client has noticed that its current connection died, it never sits in `Ready`
with nobody trying to reconnect.

**Harm.** `State()` reports `Ready` on a dead socket, no reconnect is attempted, and requests,
orders included, return success and are never delivered.

**Status.** Holds at the sync commit. The bug this check found is under [History](#history).

## Does my change touch this?

Covered, in `client/client.go`:

- `Connect`, from Step 4 on
- `dispatchLoop`, both the feeder and the drainer
- `handleConnectionLost`, `reconnectLoop`, `releaseConnection`, `finishReconnect`
- `waitForReady`, `setNextOrderID`, `setState`

Relied on, so a change to these can invalidate the model:

- `TCP.readLoop` and `TCP.Close` in `internal/transport/tcp.go`: the message channel closes only
  after every message already read has been queued
- `Unbounded.Pop` in `internal/queue/unbounded.go`: queued items are still returned after `Close`

Any new code that writes `Client.state`, `transport`, `orderIDReady`, `connSeq`, or
`lostSeq` counts too.

Sync commit: `73fcefe`. The model was last confirmed to describe the code there. To see what has
changed since:

```bash
git diff 73fcefe -- client/client.go internal/transport/tcp.go internal/queue/unbounded.go
```

## Run it

```bash
formal/reconnect/run.sh
```

It takes about 15 seconds and needs Java 8 or later and Go. The first run downloads TLC 1.7.4 into
the gitignored `formal/reconnect/.tools/` and verifies its checksum.

| Exit | Meaning |
| --- | --- |
| 0 | Every line says `ok`. The property holds in the model and in the replay. |
| 1 | `FAIL` lines: the code breaks the property. The model's steps are listed. |
| 2 | A `WRONG` line, or a tool failure. The check itself is unsound, so fix it before trusting it. |

It runs two different things, and a change needs both:

- **The model**, `Reconnect.tla`, covers every ordering but knows only what is written in it. It
  does not read `client.go`. After changing covered code, compare each changed step with the action
  whose comment names it, and update the action first.
- **The replay**, `replay/replay_test.go`, drives the real client through the known bad orderings,
  40 times each. It catches those orderings only, and by timing, so a pass is weaker evidence than
  a model pass.

## When it fails

Walk the listed steps through `client.go`. Each name is an action in `Reconnect.tla`, and its
comment gives the code it stands for.

- **A step cannot happen in the code:** the model is wrong. Fix the model, not the property.
- **Every step can happen:** it is a bug. Report the steps and the harm. Never weaken
  `LossIsNeverForgotten` to get a pass.

## History

Until `1057e16`, `handleConnectionLost` ignored a loss while the state was `Reconnecting`, on the
assumption that it came from an abandoned transport. It could also be the transport being brought
up:

1. The connection drops, and `reconnectLoop` dials a new one.
2. The gateway sends `NextValidID`, then drops that connection too.
3. The feeder sees the close. The state is `Reconnecting`, so `handleConnectionLost` returned.
4. `waitForReady` saw that `NextValidID` had arrived and set `Ready`. `reconnectLoop` returned.

Now `handleConnectionLost` records the loss in `lostSeq` and reads the state under `Client.mu`, and
`waitForReady` checks `lostSeq` under the same lock before it sets `Ready`. Keep both halves under
that lock. `CODE_GUARDED` in `run.sh` says which of the two designs `client.go` follows, and the old
one stays in the model to show that the check can fail.

The regression tests are `TestReconnect_DroppedAfterNextValidID` and
`TestConnect_DroppedAfterNextValidID` in `client/reconnect_test.go`. They force the bad ordering
every time and run in the normal suite.

## Changing the check

- **The code changed shape, but the promise did not:** update the matching actions from the code
  before rerunning, so the result cannot shape the update. Then break the new code on purpose,
  confirm the check fails, and undo the break.
- **The promise changed on purpose:** change `LossIsNeverForgotten`, and cite the evidence in the
  commit message.

Move the sync commit only after confirming that every action still matches the code.

## Not covered

- More than four TCP sessions in one run
- `Disconnect`, and anything racing with it
- `Connect` timing out or being cancelled
- Whether recovery eventually succeeds, order ID reuse, and requests in flight during a loss
