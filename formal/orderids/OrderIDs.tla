------------------------------ MODULE OrderIDs ------------------------------
(* The order ID counter of client/client.go, Client.nextOrderID.

   Property: NextOrderID never returns the same ID twice in a client's life.

   Harm when it breaks: two different orders go out under one ID. PlaceOrder
   with an ID that is already in use is a request to modify that order, so the
   second order can change or be rejected against the first.

   Each action is one step that is indivisible in the code: one atomic
   operation on the counter, or one message moving through a FIFO. *)
EXTENDS Naturals, Sequences

CONSTANTS
  MaxDraws,    \* calls to NextOrderID, direct or through PlaceOrder(ctx, 0, ...)
  MaxReqIDs,   \* calls to ReqIDs
  MaxSession,  \* connections, so MaxSession - 1 reconnects
  Monotonic    \* TRUE is client.go as written. FALSE is the design before
               \* the fix, kept to show that the property can fail.

Draws == 1..MaxDraws
Sessions == 1..MaxSession

VARIABLES
  next,      \* Client.nextOrderID
  drawn,     \* how many IDs have been drawn
  drawnID,   \* the ID each draw returned
  sent,      \* draws whose order has been sent
  reqs,      \* ReqIDs calls so far
  session,   \* the current connection
  out,       \* client to gateway, per connection: 0 is reqIds, n > 0 is order n
  in,        \* NextValidID messages on their way to the client, per connection
  gwNext     \* the gateway's next valid order ID

vars == <<next, drawn, drawnID, sent, reqs, session, out, in, gwNext>>

Max(a, b) == IF a > b THEN a ELSE b

(* The gateway sends NextValidID unasked on every new connection. *)
Init ==
  /\ next = 0
  /\ drawn = 0
  /\ drawnID = [d \in Draws |-> 0]
  /\ sent = {}
  /\ reqs = 0
  /\ session = 1
  /\ out = [s \in Sessions |-> <<>>]
  /\ gwNext = 1
  /\ in = [s \in Sessions |-> IF s = 1 THEN <<1>> ELSE <<>>]

----------------------------------------------------------------------------
(* Client *)

DrawID ==                             \* NextOrderID: c.nextOrderID.Add(1)
  /\ drawn < MaxDraws
  /\ drawn' = drawn + 1
  /\ next' = next + 1
  /\ drawnID' = [drawnID EXCEPT ![drawn + 1] = next + 1]
  /\ UNCHANGED <<sent, reqs, session, out, in, gwNext>>

SendOrder(d) ==                       \* PlaceOrder: any time after the draw
  /\ d <= drawn /\ d \notin sent
  /\ sent' = sent \cup {d}
  /\ out' = [out EXCEPT ![session] = Append(@, drawnID[d])]
  /\ UNCHANGED <<next, drawn, drawnID, reqs, session, in, gwNext>>

SendReqIDs ==                         \* ReqIDs
  /\ reqs < MaxReqIDs
  /\ reqs' = reqs + 1
  /\ out' = [out EXCEPT ![session] = Append(@, 0)]
  /\ UNCHANGED <<next, drawn, drawnID, sent, session, in, gwNext>>

HandleNextValidID(s) ==               \* setNextOrderID: the compare-and-swap that wins,
                                      \* or the Load that finds nothing to raise
  /\ in[s] # <<>>
  /\ next' = IF Monotonic THEN Max(next, Head(in[s])) ELSE Head(in[s])
  /\ in' = [in EXCEPT ![s] = Tail(@)]
  /\ UNCHANGED <<drawn, drawnID, sent, reqs, session, out, gwNext>>

----------------------------------------------------------------------------
(* IB Gateway. It handles one connection's messages in order. *)

GatewayReads(s) ==
  /\ out[s] # <<>>
  /\ out' = [out EXCEPT ![s] = Tail(@)]
  /\ IF Head(out[s]) = 0
       THEN in' = [in EXCEPT ![s] = Append(@, gwNext)] /\ UNCHANGED gwNext
       ELSE gwNext' = Max(gwNext, Head(out[s]) + 1) /\ UNCHANGED in
  /\ UNCHANGED <<next, drawn, drawnID, sent, reqs, session>>

(* The connection drops and a new one is made. Whatever the gateway had not
   read is lost. NextValidIDs already read by the client can still be handled
   late, because the old dispatchLoop drains its queue. *)
Reconnect ==
  /\ session < MaxSession
  /\ session' = session + 1
  /\ out' = [out EXCEPT ![session] = <<>>]
  /\ in' = [in EXCEPT ![session + 1] = <<gwNext>>]
  /\ UNCHANGED <<next, drawn, drawnID, sent, reqs, gwNext>>

----------------------------------------------------------------------------
AllDone ==
  /\ drawn = MaxDraws /\ sent = Draws /\ reqs = MaxReqIDs /\ session = MaxSession
  /\ \A s \in Sessions : out[s] = <<>> /\ in[s] = <<>>

Rest == AllDone /\ UNCHANGED vars     \* a valid end state, as an explicit no-op

Next ==
  \/ DrawID \/ SendReqIDs \/ Reconnect \/ Rest
  \/ \E d \in Draws : SendOrder(d)
  \/ \E s \in Sessions : HandleNextValidID(s) \/ GatewayReads(s)

Spec == Init /\ [][Next]_vars

NoIDDrawnTwice ==
  \A d, e \in 1..drawn : d # e => drawnID[d] # drawnID[e]

(* run.sh checks that this is violated, so a pass of the property above cannot
   come from a model that never finishes a full run. *)
NeverFinishes == ~AllDone
=============================================================================
