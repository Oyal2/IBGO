package event

import (
	"time"

	"github.com/Oyal2/IBGO/contract"
)

// ContractDescription pairs a matching contract with the derivative
// security types available for it, as returned by ReqMatchingSymbols.
type ContractDescription struct {
	Contract           contract.Contract
	DerivativeSecTypes []string
}

// SymbolSamples delivers the results of a ReqMatchingSymbols request
// (the official symbolSamples callback).
type SymbolSamples struct {
	ReqID        int
	Descriptions []ContractDescription
	Timestamp    time.Time
}
