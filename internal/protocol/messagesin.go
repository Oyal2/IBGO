package protocol

import (
	"time"

	"github.com/Oyal2/IBGO/event"
)

// This file contains standalone parse functions for incoming (TWS/Gateway → client)
// messages. Each function takes a Decoder positioned after the message type ID
// and returns a typed event.
//
// The dispatcher calls these functions to convert raw wire bytes into typed
// events for the consumer channels.

// ParseTickPrice parses an InTickPrice message.
// Fields: [version] [reqID] [tickType] [price] [size] [attribs]
func ParseTickPrice(dec Decoder) event.Tick {
	_ = dec.Int() // version
	return event.Tick{
		ReqID:     dec.Int(),
		TickType:  dec.Int(),
		Price:     dec.Float(),
		Size:      dec.Float(),
		Timestamp: time.Now(),
	}
}

// ParseTickSize parses an InTickSize message.
// Fields: [version] [reqID] [tickType] [size]
func ParseTickSize(dec Decoder) event.Tick {
	_ = dec.Int() // version
	return event.Tick{
		ReqID:     dec.Int(),
		TickType:  dec.Int(),
		Size:      dec.Float(),
		Timestamp: time.Now(),
	}
}

// ParseTickString parses an InTickString message.
// Fields: [version] [reqID] [tickType] [value]
func ParseTickString(dec Decoder) event.Tick {
	_ = dec.Int() // version
	return event.Tick{
		ReqID:     dec.Int(),
		TickType:  dec.Int(),
		Value:     dec.String(),
		Timestamp: time.Now(),
	}
}

// ParseTickGeneric parses an InTickGeneric message.
// Fields: [version] [reqID] [tickType] [value]
func ParseTickGeneric(dec Decoder) event.Tick {
	_ = dec.Int() // version
	return event.Tick{
		ReqID:     dec.Int(),
		TickType:  dec.Int(),
		Price:     dec.Float(),
		Timestamp: time.Now(),
	}
}

// ParseNextValidID parses an InNextValidID message.
// Fields: [version] [orderID]
func ParseNextValidID(dec Decoder) int {
	_ = dec.Int() // version
	return dec.Int()
}

// ParseErrMsg parses an InErrMsg message.
// Fields: [version] [reqID] [code] [message]
func ParseErrMsg(dec Decoder) event.IBError {
	_ = dec.Int() // version
	reqID := dec.Int()
	code := dec.Int()
	msg := dec.String()

	return event.IBError{
		ReqID:     reqID,
		Code:      code,
		Message:   msg,
		Severity:  event.ClassifyError(code),
		Timestamp: time.Now(),
	}
}

// ParseOrderStatus parses an InOrderStatus message.
// v9.72+: no version field.
// Fields: [orderID] [status] [filled] [remaining] [avgFillPrice]
//
//	[permID] [parentID] [lastFillPrice] [clientID] [whyHeld]
func ParseOrderStatus(dec Decoder) event.Order {
	orderID := dec.Int()
	status := dec.String()
	filled := dec.Float()
	remaining := dec.Float()
	avgFillPrice := dec.Float()
	permID := dec.Int()
	_ = dec.Int() // parentID
	lastFillPrice := dec.Float()
	clientID := dec.Int()
	whyHeld := dec.String()

	return event.Order{
		Type:          classifyOrderStatus(status),
		OrderID:       orderID,
		ClientID:      clientID,
		PermID:        permID,
		Status:        status,
		Filled:        filled,
		Remaining:     remaining,
		AvgFillPrice:  avgFillPrice,
		LastFillPrice: lastFillPrice,
		WhyHeld:       whyHeld,
		Timestamp:     time.Now(),
	}
}

// ParseCurrentTime parses an InCurrentTime message.
// Fields: [version] [epoch]
func ParseCurrentTime(dec Decoder) time.Time {
	_ = dec.Int() // version
	return time.Unix(dec.Int64(), 0)
}

// ParseManagedAccounts parses an InManagedAccts message.
// Fields: [version] [accountsList]
// Returns a comma-separated string of account codes.
func ParseManagedAccounts(dec Decoder) string {
	_ = dec.Int() // version
	return dec.String()
}

// ParseAccountValue parses an InAcctValue message.
// Fields: [version] [key] [value] [currency] [account]
func ParseAccountValue(dec Decoder) event.Account {
	_ = dec.Int() // version
	return event.Account{
		Key:      dec.String(),
		Value:    dec.String(),
		Currency: dec.String(),
		Account:  dec.String(),
	}
}

// ParsePositionData parses an InPositionData message.
// Fields: [version] [account] [conID] [symbol] [secType]
//
//	[lastTradeDateOrContractMonth] [strike] [right] [multiplier]
//	[exchange] [currency] [localSymbol] [tradingClass]
//	[quantity] [avgCost]
func ParsePositionData(dec Decoder) event.Position {
	_ = dec.Int() // version
	account := dec.String()
	conID := dec.Int()
	symbol := dec.String()
	secType := dec.String()
	_ = dec.String() // lastTradeDateOrContractMonth
	_ = dec.Float()  // strike
	_ = dec.String() // right
	_ = dec.String() // multiplier
	exchange := dec.String()
	currency := dec.String()
	_ = dec.String() // localSymbol
	_ = dec.String() // tradingClass
	quantity := dec.Float()
	avgCost := dec.Float()

	return event.Position{
		Account:  account,
		ConID:    conID,
		Symbol:   symbol,
		SecType:  secType,
		Exchange: exchange,
		Currency: currency,
		Quantity: quantity,
		AvgCost:  avgCost,
	}
}

// ParseHistoricalBars parses an InHistoricalData message and returns
// all bars in the response.
// Fields: [reqID] [startDate] [endDate] [count] [bar fields...]
func ParseHistoricalBars(dec Decoder) (reqID int, ohlcvs []event.OHLCV) {
	reqID = dec.Int()
	_ = dec.String() // startDate
	_ = dec.String() // endDate
	count := dec.Int()

	ohlcvs = make([]event.OHLCV, 0, count)
	for i := 0; i < count; i++ {
		ohlcvs = append(ohlcvs, event.OHLCV{
			Date:   dec.String(),
			Open:   dec.Float(),
			High:   dec.Float(),
			Low:    dec.Float(),
			Close:  dec.Float(),
			Volume: dec.Float(),
			WAP:    dec.Float(),
			Count:  dec.Int(),
		})
	}
	return reqID, ohlcvs
}

// ParseRealTimeBar parses an InRealTimeBars message.
// Fields: [version] [reqID] [date] [open] [high] [low] [close] [volume] [wap] [count]
func ParseRealTimeBar(dec Decoder) (reqID int, ohlcv event.OHLCV) {
	_ = dec.Int() // version
	reqID = dec.Int()
	ohlcv = event.OHLCV{
		Date:   dec.String(),
		Open:   dec.Float(),
		High:   dec.Float(),
		Low:    dec.Float(),
		Close:  dec.Float(),
		Volume: dec.Float(),
		WAP:    dec.Float(),
		Count:  dec.Int(),
	}
	return reqID, ohlcv
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func classifyOrderStatus(status string) event.OrderType {
	switch status {
	case "Submitted", "PreSubmitted":
		return event.OrderTypeSubmitted
	case "Filled":
		return event.OrderTypeFilled
	case "Cancelled":
		return event.OrderTypeCancelled
	case "Inactive":
		return event.OrderTypeError
	default:
		return event.OrderTypeSubmitted
	}
}
