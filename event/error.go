package event

import "time"

// ErrorSeverity classifies error codes returned by IB Gateway/TWS.
type ErrorSeverity int

const (
	// ErrorSeverityUnknown is the zero value. It should not appear in practice.
	ErrorSeverityUnknown ErrorSeverity = iota

	// ErrorSeverityInfo indicates an informational message
	// (e.g., market data farm connected, code 2104/2106/2158).
	ErrorSeverityInfo

	// ErrorSeverityWarning indicates a warning that may resolve on its own
	// (e.g., market data farm disconnected, code 2103/2105).
	ErrorSeverityWarning

	// ErrorSeverityError indicates a request-level error
	// (e.g., invalid contract, no market data permissions).
	ErrorSeverityError

	// ErrorSeveritySystem indicates a system-level error
	// (e.g., connectivity lost, authentication failure, code 1100-1102).
	ErrorSeveritySystem
)

// String returns a human-readable representation of the ErrorSeverity.
func (s ErrorSeverity) String() string {
	switch s {
	case ErrorSeverityInfo:
		return "info"
	case ErrorSeverityWarning:
		return "warning"
	case ErrorSeverityError:
		return "error"
	case ErrorSeveritySystem:
		return "system"
	default:
		return "unknown"
	}
}

// IBError represents an error or informational message from IB Gateway/TWS.
type IBError struct {
	ReqID     int           // -1 for system/connection errors.
	Code      int           // IB error code.
	Message   string        // Human-readable message from IB.
	Severity  ErrorSeverity // Classified severity level.
	Timestamp time.Time

	// ErrorTime is the server-reported time of the error, populated only
	// for server >= 194 (ERROR_TIME). Zero value otherwise.
	ErrorTime time.Time
}

// ClassifyError determines the ErrorSeverity for a given IB error code.
//
// IB error codes follow loose ranges:
//   - 1100-1102: System connectivity (lost, restored)
//   - 2100-2199: Informational / warning (data farm status)
//   - 2104, 2106, 2158: Data farm connected (informational)
//   - 2103, 2105: Data farm disconnected (warning)
//   - 200-499: Request-level errors
func ClassifyError(code int) ErrorSeverity {
	switch {
	case code == 2104 || code == 2106 || code == 2158:
		return ErrorSeverityInfo
	case code >= 2100 && code <= 2199:
		return ErrorSeverityWarning
	case code >= 1100 && code <= 1102:
		return ErrorSeveritySystem
	default:
		return ErrorSeverityError
	}
}
