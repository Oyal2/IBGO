package event

import "time"

// Verify reports on IB's internal ISV (independent software vendor)
// verification handshake for third-party programs. It is delivered in four
// shapes on the same channel, corresponding to the four incoming
// verify/auth messages:
//
//   - verifyMessageAPI (reply to VerifyRequest): ApiData populated.
//   - verifyCompleted (reply to VerifyMessage): Completed=true,
//     Successful/ErrorText populated.
//   - verifyAndAuthMessageAPI (reply to VerifyAndAuthRequest): Auth=true,
//     ApiData and Challenge populated.
//   - verifyAndAuthCompleted (reply to VerifyAndAuthMessage): Auth=true,
//     Completed=true, Successful/ErrorText populated.
type Verify struct {
	ApiData   string // Set by verifyMessageAPI / verifyAndAuthMessageAPI.
	Challenge string // Set by verifyAndAuthMessageAPI (xyzChallenge).
	Auth      bool   // True for the verifyAndAuth* variants.

	Completed  bool // True for verifyCompleted / verifyAndAuthCompleted.
	Successful bool
	ErrorText  string

	Timestamp time.Time
}
