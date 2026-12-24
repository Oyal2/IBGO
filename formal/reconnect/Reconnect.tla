----------------------------- MODULE Reconnect -----------------------------
(* The connection-recovery logic of client/client.go.

   Property: a lost connection is never forgotten. Once the client has noticed
   that its current connection died, it does not sit in Ready with nobody
   trying to reconnect.

   Harm when it breaks: State() says Ready on a dead socket, no reconnect is
   ever attempted, and requests, orders included, return success and go nowhere.

   Each action below is one step that is indivisible in the code: one atomic
   load or store, one channel operation, or one section under Client.mu. *)
EXTENDS Naturals

CONSTANTS
  MaxSession,     \* how many TCP sessions the gateway accepts in one run
  AutoReconnect,  \* opts.autoReconnect
  Guarded         \* TRUE is client.go as written. FALSE is the design before
                  \* the fix, kept to show that the property can fail.

Sessions == 1..MaxSession

VARIABLES
  state,      \* Client.state
  transport,  \* Client.transport, as a session number
  used,       \* sessions dialed so far
  conn,       \* the socket of each session: none, live, lost
  id,         \* NextValidID of each session: unsent, wire, queued, handled, dropped
  gate,       \* session whose orderIDReady channel is installed
  gateClosed, \* whether that session's orderIDReady channel is closed
  feeder,     \* dispatchLoop feeder goroutine of each session
  connect,    \* the goroutine inside Connect()
  loop,       \* reconnectLoop goroutine, named by the session whose loss spawned it
  loopConn,   \* session that loop is bringing up
  readGate,   \* session whose gate each waitForReady call reads: 0 is Connect
  lossSeen    \* losses recorded in Client.lostSeq

vars == <<state, transport, used, conn, id, gate, gateClosed, feeder, connect,
          loop, loopConn, readGate, lossSeen>>

(* A loss of session s or a later one: c.lostSeq >= seq in waitForReady. *)
LostSince(s) == \E n \in s..MaxSession : lossSeen[n]

(* Starts inside Connect(), just after setState(ConnStateConnected). *)
Init ==
  /\ state = "Connected"
  /\ transport = 1
  /\ used = 1
  /\ conn = [s \in Sessions |-> IF s = 1 THEN "live" ELSE "none"]
  /\ id = [s \in Sessions |-> "unsent"]
  /\ gate = 1
  /\ gateClosed = [s \in Sessions |-> FALSE]
  /\ feeder = [s \in Sessions |-> "none"]
  /\ connect = "start"
  /\ loop = [s \in Sessions |-> "none"]
  /\ loopConn = [s \in Sessions |-> 0]
  /\ readGate = [w \in 0..MaxSession |-> 0]
  /\ lossSeen = [s \in Sessions |-> FALSE]

----------------------------------------------------------------------------
(* IB Gateway *)

GatewaySendsNextValidID(s) ==
  /\ conn[s] = "live" /\ id[s] = "unsent"
  /\ id' = [id EXCEPT ![s] = "wire"]
  /\ UNCHANGED <<state, transport, used, conn, gate, gateClosed, feeder, connect,
                 loop, loopConn, lossSeen, readGate>>

GatewayDrops(s) ==
  /\ conn[s] = "live"
  /\ conn' = [conn EXCEPT ![s] = "lost"]
  /\ UNCHANGED <<state, transport, used, id, gate, gateClosed, feeder, connect,
                 loop, loopConn, lossSeen, readGate>>

----------------------------------------------------------------------------
(* dispatchLoop: the feeder and drainer goroutines of one session *)

FeederPushes(s) ==                    \* case data, ok := <-msgs, then q.Push
  /\ feeder[s] = "reading" /\ id[s] = "wire"
  /\ id' = [id EXCEPT ![s] = "queued"]
  /\ UNCHANGED <<state, transport, used, conn, gate, gateClosed, feeder, connect,
                 loop, loopConn, lossSeen, readGate>>

FeederSeesClose(s) ==                 \* !ok: buffered messages are read first
  /\ feeder[s] = "reading" /\ conn[s] = "lost" /\ id[s] # "wire"
  /\ feeder' = [feeder EXCEPT ![s] = "lost"]
  /\ UNCHANGED <<state, transport, used, conn, id, gate, gateClosed, connect,
                 loop, loopConn, lossSeen, readGate>>

DrainerHandlesID(s) ==                \* setNextOrderID closes the CURRENT gate
  /\ id[s] = "queued"
  /\ id' = [id EXCEPT ![s] = "handled"]
  /\ gateClosed' = [gateClosed EXCEPT ![gate] = TRUE]
  /\ UNCHANGED <<state, transport, used, conn, gate, feeder, connect,
                 loop, loopConn, lossSeen, readGate>>

----------------------------------------------------------------------------
(* handleConnectionLost, on the feeder goroutine *)

LostWithoutAutoReconnect(s) ==        \* setState(ConnStateDisconnected)
  /\ feeder[s] = "lost" /\ ~AutoReconnect
  /\ state' = "Disconnected"
  /\ lossSeen' = [lossSeen EXCEPT ![s] = Guarded]
  /\ feeder' = [feeder EXCEPT ![s] = "done"]
  /\ UNCHANGED <<transport, used, conn, id, gate, gateClosed, connect, loop, loopConn,
                 readGate>>

LostChecksState(s) ==                 \* if c.State() == ConnStateReconnecting
  /\ feeder[s] = "lost" /\ AutoReconnect /\ ~Guarded
  /\ feeder' = [feeder EXCEPT ![s] = IF state = "Reconnecting" THEN "done" ELSE "spawn"]
  /\ UNCHANGED <<state, transport, used, conn, id, gate, gateClosed, connect,
                 loop, loopConn, lossSeen, readGate>>

LostSpawnsLoop(s) ==                  \* setState(Reconnecting); go reconnectLoop()
  /\ feeder[s] = "spawn"
  /\ state' = "Reconnecting"
  /\ feeder' = [feeder EXCEPT ![s] = "done"]
  /\ loop' = [loop EXCEPT ![s] = "release"]
  /\ UNCHANGED <<transport, used, conn, id, gate, gateClosed, connect, loopConn, lossSeen,
                 readGate>>

(* The section under c.mu: record the loss and choose who recovers. *)
LostGuarded(s) ==
  /\ feeder[s] = "lost" /\ AutoReconnect /\ Guarded
  /\ lossSeen' = [lossSeen EXCEPT ![s] = TRUE]
  /\ feeder' = [feeder EXCEPT ![s] = "done"]
  /\ IF state = "Reconnecting"
       THEN UNCHANGED <<state, loop>>
       ELSE /\ state' = "Reconnecting"
            /\ loop' = [loop EXCEPT ![s] = "release"]
  /\ UNCHANGED <<transport, used, conn, id, gate, gateClosed, connect, loopConn, readGate>>

----------------------------------------------------------------------------
(* Connect(), from Step 4 on *)

ConnectStartsDispatch ==              \* go c.dispatchLoop()
  /\ connect = "start"
  /\ feeder' = [feeder EXCEPT ![1] = "reading"]
  /\ connect' = "read"
  /\ UNCHANGED <<state, transport, used, conn, id, gate, gateClosed, loop, loopConn,
                 lossSeen, readGate>>

ConnectReadsGate ==                   \* gate, seq := c.orderIDReady, c.connSeq
  /\ connect = "read"
  /\ connect' = "wait"
  /\ readGate' = [readGate EXCEPT ![0] = gate]
  /\ UNCHANGED <<state, transport, used, conn, id, gate, gateClosed, feeder, loop,
                 loopConn, lossSeen>>

ConnectGateOpens ==                   \* case <-gate
  /\ connect = "wait" /\ gateClosed[readGate[0]]
  /\ connect' = "ready"
  /\ UNCHANGED <<state, transport, used, conn, id, gate, gateClosed, feeder, loop,
                 loopConn, lossSeen, readGate>>

ConnectSetsReady ==                   \* setState(ConnStateReady)
  /\ connect = "ready"
  /\ ~(Guarded /\ LostSince(readGate[0]))
  /\ connect' = "done"
  /\ state' = "Ready"
  /\ UNCHANGED <<transport, used, conn, id, gate, gateClosed, feeder, loop, loopConn,
                 lossSeen, readGate>>

(* ErrNotConnected: Connect cancels the client context, waits for every
   goroutine, then sets Disconnected. That is one step here because nothing it
   stops can act after wg.Wait returns, and Disconnected is written last. *)
ConnectFails ==
  /\ connect = "ready"
  /\ Guarded /\ LostSince(readGate[0])
  /\ connect' = "failed"
  /\ state' = "Disconnected"
  /\ conn' = [s \in Sessions |-> IF conn[s] = "live" THEN "lost" ELSE conn[s]]
  /\ id' = [s \in Sessions |-> IF id[s] = "queued" THEN "dropped" ELSE id[s]]
  /\ feeder' = [s \in Sessions |-> IF feeder[s] = "none" THEN "none" ELSE "done"]
  /\ loop' = [s \in Sessions |-> IF loop[s] = "none" THEN "none" ELSE "done"]
  /\ UNCHANGED <<transport, used, gate, gateClosed, loopConn, lossSeen, readGate>>

----------------------------------------------------------------------------
(* reconnectLoop and finishReconnect. A failed dial changes nothing, so it is
   not an action: the loop just stays in "dial". *)

LoopReleases(l) ==                    \* releaseConnection: tp.Close() on c.transport
  /\ loop[l] = "release"
  /\ conn' = [conn EXCEPT ![transport] = "lost"]
  /\ \/ UNCHANGED id
     \/ id[transport] = "wire" /\ id' = [id EXCEPT ![transport] = "dropped"]
  /\ loop' = [loop EXCEPT ![l] = "dial"]
  /\ UNCHANGED <<state, transport, used, gate, gateClosed, feeder, connect, loopConn,
                 lossSeen, readGate>>

LoopDials(l) ==                       \* tp.Connect succeeds
  /\ loop[l] = "dial" /\ used < MaxSession
  /\ used' = used + 1
  /\ conn' = [conn EXCEPT ![used + 1] = "live"]
  /\ loopConn' = [loopConn EXCEPT ![l] = used + 1]
  /\ loop' = [loop EXCEPT ![l] = "install"]
  /\ UNCHANGED <<state, transport, id, gate, gateClosed, feeder, connect, lossSeen, readGate>>

LoopInstalls(l) ==                    \* the section under c.mu, then go dispatchLoop()
  /\ loop[l] = "install"
  /\ transport' = loopConn[l]
  /\ gate' = loopConn[l]
  /\ feeder' = [feeder EXCEPT ![loopConn[l]] = "reading"]
  /\ loop' = [loop EXCEPT ![l] = "read"]
  /\ UNCHANGED <<state, used, conn, id, gateClosed, connect, loopConn, lossSeen, readGate>>

LoopReadsGate(l) ==                   \* gate, seq := c.orderIDReady, c.connSeq
  /\ loop[l] = "read"
  /\ loop' = [loop EXCEPT ![l] = "wait"]
  /\ readGate' = [readGate EXCEPT ![l] = gate]
  /\ UNCHANGED <<state, transport, used, conn, id, gate, gateClosed, feeder, connect,
                 loopConn, lossSeen>>

LoopGateOpens(l) ==                   \* case <-gate
  /\ loop[l] = "wait" /\ gateClosed[readGate[l]]
  /\ loop' = [loop EXCEPT ![l] = "ready"]
  /\ UNCHANGED <<state, transport, used, conn, id, gate, gateClosed, feeder, connect,
                 loopConn, lossSeen, readGate>>

LoopTimesOut(l) ==                    \* ErrConnectTimeout: tp.Close(), then back off
  /\ loop[l] = "wait"
  /\ conn' = [conn EXCEPT ![loopConn[l]] = "lost"]
  /\ \/ UNCHANGED id
     \/ id[loopConn[l]] = "wire" /\ id' = [id EXCEPT ![loopConn[l]] = "dropped"]
  /\ loop' = [loop EXCEPT ![l] = "dial"]
  /\ UNCHANGED <<state, transport, used, gate, gateClosed, feeder, connect, loopConn,
                 lossSeen, readGate>>

LoopSetsReady(l) ==                   \* setState(ConnStateReady), then return
  /\ loop[l] = "ready"
  /\ IF Guarded /\ LostSince(readGate[l])
       THEN loop' = [loop EXCEPT ![l] = "dial"] /\ UNCHANGED state
       ELSE loop' = [loop EXCEPT ![l] = "done"] /\ state' = "Ready"
  /\ UNCHANGED <<transport, used, conn, id, gate, gateClosed, feeder, connect, loopConn,
                 lossSeen, readGate>>

----------------------------------------------------------------------------
(* Valid end states, as an explicit no-op: every session has been used and lost
   and all goroutines are finished, waiting on a timeout, or redialing. *)
Rest ==
  /\ \A s \in Sessions : conn[s] # "live" /\ feeder[s] \in {"none", "done"}
                         /\ id[s] # "queued"
  /\ connect \in {"wait", "done", "failed"}
  /\ \A l \in Sessions : loop[l] \in {"none", "done", "dial"}
  /\ UNCHANGED vars

Next ==
  \/ \E s \in Sessions :
       \/ GatewaySendsNextValidID(s) \/ GatewayDrops(s)
       \/ FeederPushes(s) \/ FeederSeesClose(s) \/ DrainerHandlesID(s)
       \/ LostWithoutAutoReconnect(s) \/ LostChecksState(s)
       \/ LostSpawnsLoop(s) \/ LostGuarded(s)
       \/ LoopReleases(s) \/ LoopDials(s) \/ LoopInstalls(s) \/ LoopReadsGate(s) \/ LoopGateOpens(s)
       \/ LoopTimesOut(s) \/ LoopSetsReady(s)
  \/ ConnectStartsDispatch \/ ConnectReadsGate \/ ConnectGateOpens
  \/ ConnectSetsReady \/ ConnectFails
  \/ Rest

Spec == Init /\ [][Next]_vars

LossIsNeverForgotten ==
  ~ /\ state = "Ready"
    /\ conn[transport] = "lost"
    /\ feeder[transport] = "done"
    /\ \A l \in Sessions : loop[l] \in {"none", "done"}

(* Reached only if the model can recover at all. run.sh checks it is violated,
   so a pass of the property above cannot come from a model that does nothing. *)
NeverRecovers == ~(state = "Ready" /\ transport > 1 /\ conn[transport] = "live")
=============================================================================
