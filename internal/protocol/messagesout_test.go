package protocol

import (
	"encoding/binary"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"os"
	"strings"
	"testing"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/order"
)

// decodeFrame strips the 4-byte length prefix and returns the payload.
func decodeFrame(t *testing.T, data []byte) []byte {
	t.Helper()
	if len(data) < 4 {
		t.Fatalf("frame too short: %d bytes", len(data))
	}
	msgLen := int(binary.BigEndian.Uint32(data[:4]))
	payload := data[4:]
	if len(payload) != msgLen {
		t.Fatalf("length header = %d, payload = %d bytes", msgLen, len(payload))
	}
	return payload
}

// assertFields decodes a framed message and checks the first N fields.
func assertFields(t *testing.T, data []byte, expected ...any) {
	t.Helper()
	payload := decodeFrame(t, data)
	d := NewDecoder(payload)

	for i, exp := range expected {
		switch want := exp.(type) {
		case int:
			got := d.Int()
			if got != want {
				t.Errorf("field[%d]: got %d, want %d", i, got, want)
			}
		case float64:
			got := d.Float()
			if want == math.MaxFloat64 {
				if got != math.MaxFloat64 {
					t.Errorf("field[%d]: got %f, want MaxFloat64 (empty)", i, got)
				}
			} else if got != want {
				t.Errorf("field[%d]: got %f, want %f", i, got, want)
			}
		case string:
			got := d.String()
			if got != want {
				t.Errorf("field[%d]: got %q, want %q", i, got, want)
			}
		case bool:
			got := d.Bool()
			if got != want {
				t.Errorf("field[%d]: got %v, want %v", i, got, want)
			}
		}
	}
}

func TestEncodeReqMarketData(t *testing.T) {
	msg := EncodeReqMarketData(
		100,      // reqID
		265598,   // conID
		"AAPL",   // symbol
		"STK",    // secType
		"",       // lastTradeDate
		0,        // strike
		"",       // right
		"",       // multiplier
		"SMART",  // exchange
		"NASDAQ", // primaryExchange
		"USD",    // currency
		"",       // localSymbol
		"",       // tradingClass
		"233",    // genericTickList
		false,    // snapshot
		false,    // regulatorySnapshot
	)

	assertFields(t, msg,
		MsgReqMktData, // msgType = 1
		11,            // version
		100,           // reqID
		265598,        // conID
		"AAPL",        // symbol
		"STK",         // secType
	)
}

func TestEncodeCancelMarketData(t *testing.T) {
	msg := EncodeCancelMarketData(100)
	assertFields(t, msg, MsgCancelMktData, 2, 100)
}

func TestEncodePlaceOrder_BasicLimit(t *testing.T) {
	con := contract.Contract{
		ConID:           265598,
		Symbol:          "AAPL",
		SecType:         "STK",
		Exchange:        "SMART",
		PrimaryExchange: "NASDAQ",
		Currency:        "USD",
	}
	ord := order.Order{
		Action:        "BUY",
		TotalQuantity: "100",
		OrderType:     "LMT",
		LmtPrice:      185.50,
		Tif:           "DAY",
		Transmit:      true,
	}
	msg := EncodePlaceOrder(176, 1, con, ord)

	assertFields(t, msg,
		MsgPlaceOrder,   // msgType = 3
		1,               // orderID
		265598,          // conID
		"AAPL",          // symbol
		"STK",           // secType
		"",              // lastTradeDate
		math.MaxFloat64, // strike: 0 means unset, encoded as empty
		"",              // right
		"",              // multiplier
		"SMART",         // exchange
		"NASDAQ",        // primaryExchange
		"USD",           // currency
		"",              // localSymbol
		"",              // tradingClass
		"",              // secIdType
		"",              // secId
		"BUY",           // action
		100.0,           // totalQuantity
		"LMT",           // orderType
		185.50,          // lmtPrice
	)
}

func TestEncodeCancelOrder(t *testing.T) {
	msg := EncodeCancelOrder(176, 42)
	assertFields(t, msg, MsgCancelOrder, 1, 42)
}

func TestEncodeReqHistoricalData(t *testing.T) {
	msg := EncodeReqHistoricalData(
		200,    // reqID
		265598, // conID
		"AAPL", "STK", "", 0, "", "", "SMART", "NASDAQ", "USD", "", "",
		false,                          // includeExpired
		"20250115 16:00:00 US/Eastern", // endDateTime
		"1 hour",                       // barSizeSetting
		"1 D",                          // durationStr
		true,                           // useRTH
		"TRADES",                       // whatToShow
		1,                              // formatDate
		false,                          // keepUpToDate
	)

	assertFields(t, msg,
		MsgReqHistoricalData, // msgType = 20
		200,                  // reqID
		265598,               // conID
		"AAPL",               // symbol
		"STK",                // secType
	)
}

func TestEncodeCancelHistoricalData(t *testing.T) {
	msg := EncodeCancelHistoricalData(200)
	assertFields(t, msg, MsgCancelHistoricalData, 1, 200)
}

func TestEncodeReqContractDetails(t *testing.T) {
	msg := EncodeReqContractDetails(
		300,    // reqID
		265598, // conID
		"AAPL", "STK", "", 0, "", "", "SMART", "NASDAQ", "USD", "", "",
		false, // includeExpired
	)

	assertFields(t, msg,
		MsgReqContractData, // msgType = 9
		8,                  // version
		300,                // reqID
		265598,             // conID
		"AAPL",             // symbol
		"STK",              // secType
	)
}

func TestEncodeReqPositions(t *testing.T) {
	msg := EncodeReqPositions()
	assertFields(t, msg, MsgReqPositions, 1)
}

func TestEncodeCancelPositions(t *testing.T) {
	msg := EncodeCancelPositions()
	assertFields(t, msg, MsgCancelPositions, 1)
}

func TestEncodeReqAccountUpdates(t *testing.T) {
	msg := EncodeReqAccountUpdates(true, "DU12345")
	assertFields(t, msg, MsgReqAccountData, 2, true, "DU12345")
}

func TestEncodeReqCurrentTime(t *testing.T) {
	msg := EncodeReqCurrentTime()
	assertFields(t, msg, MsgReqCurrentTime, 1)
}

func TestEncodeReqIDs(t *testing.T) {
	msg := EncodeReqIDs()
	assertFields(t, msg, MsgReqIDs, 1, 1)
}

func TestEncodeReqOpenOrders(t *testing.T) {
	msg := EncodeReqOpenOrders()
	assertFields(t, msg, MsgReqOpenOrders, 1)
}

func TestEncodeReqAllOpenOrders(t *testing.T) {
	msg := EncodeReqAllOpenOrders()
	assertFields(t, msg, MsgReqAllOpenOrders, 1)
}

func TestEncodeReqRealTimeBars(t *testing.T) {
	msg := EncodeReqRealTimeBars(
		400,    // reqID
		265598, // conID
		"AAPL", "STK", "", 0, "", "", "SMART", "NASDAQ", "USD", "", "",
		5,        // barSize
		"TRADES", // whatToShow
		true,     // useRTH
	)

	assertFields(t, msg,
		MsgReqRealTimeBars, // msgType = 50
		3,                  // version
		400,                // reqID
		265598,             // conID
		"AAPL",             // symbol
	)
}

func TestEncodeCancelRealTimeBars(t *testing.T) {
	msg := EncodeCancelRealTimeBars(400)
	assertFields(t, msg, MsgCancelRealTimeBars, 1, 400)
}

func TestEncodeReqMatchingSymbols(t *testing.T) {
	msg := EncodeReqMatchingSymbols(500, "AAPL")
	assertFields(t, msg, MsgReqMatchingSymbols, 500, "AAPL")
}

func TestEncodeMessages_AllFramed(t *testing.T) {
	// Verify every message builder produces a valid frame.
	messages := []struct {
		name string
		data []byte
	}{
		{"ReqMarketData", EncodeReqMarketData(1, 0, "X", "STK", "", 0, "", "", "SMART", "", "USD", "", "", "", false, false)},
		{"CancelMarketData", EncodeCancelMarketData(1)},
		{"PlaceOrder", EncodePlaceOrder(176, 1,
			contract.Contract{Symbol: "X", SecType: "STK", Exchange: "SMART", Currency: "USD"},
			order.Order{Action: "BUY", TotalQuantity: "1", OrderType: "MKT", Tif: "DAY", Transmit: false})},
		{"CancelOrder", EncodeCancelOrder(176, 1)},
		{"ReqHistoricalData", EncodeReqHistoricalData(1, 0, "X", "STK", "", 0, "", "", "SMART", "", "USD", "", "", false, "", "1 hour", "1 D", true, "TRADES", 1, false)},
		{"CancelHistoricalData", EncodeCancelHistoricalData(1)},
		{"ReqContractDetails", EncodeReqContractDetails(1, 0, "X", "STK", "", 0, "", "", "SMART", "", "USD", "", "", false)},
		{"ReqPositions", EncodeReqPositions()},
		{"CancelPositions", EncodeCancelPositions()},
		{"ReqAccountUpdates", EncodeReqAccountUpdates(true, "DU123")},
		{"ReqCurrentTime", EncodeReqCurrentTime()},
		{"ReqIDs", EncodeReqIDs()},
		{"ReqOpenOrders", EncodeReqOpenOrders()},
		{"ReqAllOpenOrders", EncodeReqAllOpenOrders()},
		{"ReqRealTimeBars", EncodeReqRealTimeBars(1, 0, "X", "STK", "", 0, "", "", "SMART", "", "USD", "", "", 5, "TRADES", true)},
		{"CancelRealTimeBars", EncodeCancelRealTimeBars(1)},
		{"ReqMatchingSymbols", EncodeReqMatchingSymbols(1, "X")},
		{"ReqExecutions", EncodeReqExecutions(176, 1, 0, "", "", "", "", "", "", 0, nil)},
		{"ReqAccountSummary", EncodeReqAccountSummary(1, "All", "NetLiquidation")},
		{"CancelAccountSummary", EncodeCancelAccountSummary(1)},
		{"ReqMarketDataType", EncodeReqMarketDataType(1)},
		{"ReqFundamentalData", EncodeReqFundamentalData(1, 0, "X", "STK", "SMART", "", "USD", "", "ReportSnapshot")},
		{"CancelFundamentalData", EncodeCancelFundamentalData(1)},
	}

	for _, m := range messages {
		t.Run(m.name, func(t *testing.T) {
			if len(m.data) < 5 { // 4-byte header + at least 1 byte payload
				t.Errorf("message too short: %d bytes", len(m.data))
			}
			msgLen := int(binary.BigEndian.Uint32(m.data[:4]))
			if msgLen != len(m.data)-4 {
				t.Errorf("frame length mismatch: header=%d, actual=%d", msgLen, len(m.data)-4)
			}
		})
	}
}

// TestEncodeBuilders_SourceReturnsFrame statically verifies that every
// Encode* builder in this package ends with `return e.Frame()`. A builder
// that returns e.Bytes() ships an unframed payload, which desynchronizes
// the TWS wire protocol for the rest of the connection.
func TestEncodeBuilders_SourceReturnsFrame(t *testing.T) {
	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}

	checked := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		file, err := parser.ParseFile(fset, entry.Name(), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", entry.Name(), err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Encode") || fn.Body == nil {
				continue
			}
			checked++
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				ret, ok := n.(*ast.ReturnStmt)
				if !ok {
					return true
				}
				for _, res := range ret.Results {
					call, ok := res.(*ast.CallExpr)
					if !ok {
						continue
					}
					sel, ok := call.Fun.(*ast.SelectorExpr)
					if ok && sel.Sel.Name == "Bytes" {
						t.Errorf("%s returns e.Bytes() at %s: must return e.Frame()",
							fn.Name.Name, fset.Position(ret.Pos()))
					}
				}
				return true
			})
		}
	}

	if checked == 0 {
		t.Fatal("no Encode* builders found; test is miswired")
	}
}
