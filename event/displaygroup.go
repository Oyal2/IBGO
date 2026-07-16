package event

import "time"

// DisplayGroup reports on TWS color-grouped window (display group) state.
// It is delivered in two shapes on the same channel:
//
//   - displayGroupList (in response to QueryDisplayGroups): Groups is
//     populated with the pipe-delimited list of available group IDs (e.g.
//     "1|2|3"); Updated is false.
//   - displayGroupUpdated (in response to SubscribeToGroupEvents, and again
//     whenever the subscribed group's selected contract changes):
//     ContractInfo is populated with the encoded contract selector;
//     Updated is true.
type DisplayGroup struct {
	ReqID int

	Groups       string // Set by displayGroupList.
	ContractInfo string // Set by displayGroupUpdated.
	Updated      bool   // True for displayGroupUpdated events.

	Timestamp time.Time
}
