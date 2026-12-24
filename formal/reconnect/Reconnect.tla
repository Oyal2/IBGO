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
  Guarded         \* FALSE is client.go as written. TRUE is the proposed fix.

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
  lossSeen    \* Guarded only: loss recorded under the same lock as the state

vars == <<state, transport, used, conn, id, gate, gateClosed, feeder, connect,
          loop, loopConn, lossSeen>>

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
  /\ lossSeen = [s \in Sessions |-> FALSE]

----------------------------------------------------------------------------
(* IB Gateway *)

GatewaySendsNextValidID(s) ==
  /\ conn[s] = "live" /\ id[s] = "unsent"
  /\ id' = [id EXCEPT ![s] = "wire"]
  /\ UNCHANGED <<state, transport, used, conn, gate, gateClosed, feeder, connect,
                 loop, loopConn, lossSeen>>

GatewayDrops(s) ==
  /\ conn[s] = "live"
  /\ conn' = [conn EXCEPT ![s] = "lost"]
  /\ UNCHANGED <<state, transport, used, id, gate, gateClosed, feeder, connect,
                 loop, loopConn, lossSeen>>

----------------------------------------------------------------------------
(* dispatchLoop: the feeder and drainer goroutines of one session *)

FeederPushes(s) ==                    \* case data, ok := <-msgs, then q.Push
  /\ feeder[s] = "reading" /\ id[s] = "wire"
  /\ id' = [id EXCEPT ![s] = "queued"]
  /\ UNCHANGED <<state, transport, used, conn, gate, gateClosed, feeder, connect,
                 loop, loopConn, lossSeen>>

FeederSeesClose(s) ==                 \* !ok: buffered messages are read first
  /\ feeder[s] = "reading" /\ conn[s] = "lost" /\ id[s] # "wire"
  /\ feeder' = [feeder EXCEPT ![s] = "lost"]
  /\ UNCHANGED <<state, transport, used, conn, id, gate, gateClosed, connect,
                 loop, loopConn, lossSeen>>

DrainerHandlesID(s) ==                \* setNextOrderID closes the CURRENT gate
  /\ id[s] = "queued"
  /\ id' = [id EXCEPT ![s] = "handled"]
  /\ gateClosed' = [gateClosed EXCEPT ![gate] = TRUE]
  /\ UNCHANGED <<state, transport, used, conn, gate, feeder, connect,
                 loop, loopConn, lossSeen>>

----------------------------------------------------------------------------
(* handleConnectionLost, on the feeder goroutine *)

LostWithoutAutoReconnect(s) ==        \* setState(ConnStateDisconnected)
  /\ feeder[s] = "lost" /\ ~AutoReconnect
  /\ state' = "Disconnected"
  /\ lossSeen' = [lossSeen EXCEPT ![s] = Guarded]
  /\ feeder' = [feeder EXCEPT ![s] = "done"]
  /\ UNCHANGED <<transport, used, conn, id, gate, gateClosed, connect, loop, loopConn>>

LostChecksState(s) ==                 \* if c.State() == ConnStateReconnecting
  /\ feeder[s] = "lost" /\ AutoReconnect /\ ~Guarded
  /\ feeder' = [feeder EXCEPT ![s] = IF state = "Reconnecting" THEN "done" ELSE "spawn"]
  /\ UNCHANGED <<state, transport, used, conn, id, gate, gateClosed, connect,
                 loop, loopConn, lossSeen>>

LostSpawnsLoop(s) ==                  \* setState(Reconnecting); go reconnectLoop()
  /\ feeder[s] = "spawn"
  /\ state' = "Reconnecting"
  /\ feeder' = [feeder EXCEPT ![s] = "done"]
  /\ loop' = [loop EXCEPT ![s] = "dial"]
  /\ UNCHANGED <<transport, used, conn, id, gate, gateClosed, connect, loopConn, lossSeen>>

(* Proposed fix: record the loss and choose who recovers under one lock. *)
LostGuarded(s) ==
  /\ feeder[s] = "lost" /\ AutoReconnect /\ Guarded
  /\ lossSeen' = [lossSeen EXCEPT ![s] = TRUE]
  /\ feeder' = [feeder EXCEPT ![s] = "done"]
  /\ IF state = "Reconnecting"
       THEN UNCHANGED <<state, loop>>
       ELSE /\ state' = "Reconnecting"
            /\ loop' = [loop EXCEPT ![s] = "dial"]
  /\ UNCHANGED <<transport, used, conn, id, gate, gateClosed, connect, loopConn>>

----------------------------------------------------------------------------
(* Connect(), from Step 4 on *)

ConnectStartsDispatch ==              \* go c.dispatchLoop()
  /\ connect = "start"
  /\ feeder' = [feeder EXCEPT ![1] = "reading"]
  /\ connect' = "wait"
  /\ UNCHANGED <<state, transport, used, conn, id, gate, gateClosed, loop, loopConn, lossSeen>>

(* waitForReady receives from orderIDGate(). The gate is read when the select
   starts, so it is session 1's gate or one a reconnect has already installed. *)
ConnectGateOpens ==
  /\ connect = "wait"
  /\ \E g \in 1..gate : gateClosed[g]
  /\ connect' = "ready"
  /\ UNCHANGED <<state, transport, used, conn, id, gate, gateClosed, feeder, loop,
                 loopConn, lossSeen>>

ConnectSetsReady ==                   \* setState(ConnStateReady)
  /\ connect = "ready"
  /\ connect' = "done"
  /\ state' = IF Guarded /\ lossSeen[1] THEN state ELSE "Ready"
  /\ UNCHANGED <<transport, used, conn, id, gate, gateClosed, feeder, loop, loopConn, lossSeen>>

----------------------------------------------------------------------------
(* reconnectLoop and finishReconnect. A failed dial changes nothing, so it is
   not an action: the loop just stays in "dial". *)

LoopDials(l) ==                       \* tp.Connect succeeds
  /\ loop[l] = "dial" /\ used < MaxSession
  /\ used' = used + 1
  /\ conn' = [conn EXCEPT ![used + 1] = "live"]
  /\ loopConn' = [loopConn EXCEPT ![l] = used + 1]
  /\ loop' = [loop EXCEPT ![l] = "install"]
  /\ UNCHANGED <<state, transport, id, gate, gateClosed, feeder, connect, lossSeen>>

LoopInstalls(l) ==                    \* the section under c.mu, then go dispatchLoop()
  /\ loop[l] = "install"
  /\ transport' = loopConn[l]
  /\ gate' = loopConn[l]
  /\ feeder' = [feeder EXCEPT ![loopConn[l]] = "reading"]
  /\ loop' = [loop EXCEPT ![l] = "wait"]
  /\ UNCHANGED <<state, used, conn, id, gateClosed, connect, loopConn, lossSeen>>

LoopGateOpens(l) ==                   \* case <-c.orderIDGate()
  /\ loop[l] = "wait"
  /\ \E g \in loopConn[l]..gate : gateClosed[g]
  /\ loop' = [loop EXCEPT ![l] = "ready"]
  /\ UNCHANGED <<state, transport, used, conn, id, gate, gateClosed, feeder, connect,
                 loopConn, lossSeen>>

LoopTimesOut(l) ==                    \* ErrConnectTimeout: tp.Close(), then back off
  /\ loop[l] = "wait"
  /\ conn' = [conn EXCEPT ![loopConn[l]] = "lost"]
  /\ \/ UNCHANGED id
     \/ id[loopConn[l]] = "wire" /\ id' = [id EXCEPT ![loopConn[l]] = "dropped"]
  /\ loop' = [loop EXCEPT ![l] = "dial"]
  /\ UNCHANGED <<state, transport, used, gate, gateClosed, feeder, connect, loopConn, lossSeen>>

LoopSetsReady(l) ==                   \* setState(ConnStateReady), then return
  /\ loop[l] = "ready"
  /\ IF Guarded /\ lossSeen[loopConn[l]]
       THEN loop' = [loop EXCEPT ![l] = "dial"] /\ UNCHANGED state
       ELSE loop' = [loop EXCEPT ![l] = "done"] /\ state' = "Ready"
  /\ UNCHANGED <<transport, used, conn, id, gate, gateClosed, feeder, connect, loopConn, lossSeen>>

----------------------------------------------------------------------------
(* Valid end states, as an explicit no-op: every session has been used and lost
   and all goroutines are finished, waiting on a timeout, or redialing. *)
Rest ==
  /\ \A s \in Sessions : conn[s] # "live" /\ feeder[s] \in {"none", "done"}
                         /\ id[s] # "queued"
  /\ connect \in {"wait", "done"}
  /\ \A l \in Sessions : loop[l] \in {"none", "done", "dial"}
  /\ UNCHANGED vars

Next ==
  \/ \E s \in Sessions :
       \/ GatewaySendsNextValidID(s) \/ GatewayDrops(s)
       \/ FeederPushes(s) \/ FeederSeesClose(s) \/ DrainerHandlesID(s)
       \/ LostWithoutAutoReconnect(s) \/ LostChecksState(s)
       \/ LostSpawnsLoop(s) \/ LostGuarded(s)
       \/ LoopDials(s) \/ LoopInstalls(s) \/ LoopGateOpens(s)
       \/ LoopTimesOut(s) \/ LoopSetsReady(s)
  \/ ConnectStartsDispatch \/ ConnectGateOpens \/ ConnectSetsReady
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
