package protocol

import (
	"fmt"

	"google.golang.org/protobuf/proto"

	"github.com/Oyal2/IBGO/contract"
	"github.com/Oyal2/IBGO/internal/protopb"
)

// This file ports the CONTRACT-DATA-family protobuf encoder (tier 205):
// client_utils.createContractDataRequestProto, gated by
// MIN_SERVER_VER_PROTOBUF_CONTRACT_DATA (common.py PROTOBUF_MSG_IDS —
// OUT.REQ_CONTRACT_DATA is the only outgoing message this tier gates;
// there is no protobuf-encoded cancelContractData, since contract details
// requests have no cancel counterpart).

// EncodeReqContractDetailsProto builds the protobuf-framed reqContractData
// message used at serverVersion >= MinServerVerProtobufContractData (205),
// porting client_utils.createContractDataRequestProto:
//
//	if isValidIntValue(reqId): contractDataRequestProto.reqId = reqId
//	contractProto = createContractProto(contract, None)
//	contractDataRequestProto.contract.CopyFrom(contractProto)
//
// The contract sub-message is built via the shared contractToProto helper
// (proto_encode_orders.go) with no order context (ord = nil), matching the
// official helper's order=None call — this request carries no per-leg
// combo prices.
func EncodeReqContractDetailsProto(reqID int, con contract.Contract) ([]byte, error) {
	req := &protopb.ContractDataRequest{}
	if isValidIntValue(reqID) {
		req.ReqId = proto.Int32(int32(reqID))
	}

	cp, err := contractToProto(&con, nil)
	if err != nil {
		return nil, err
	}
	req.Contract = cp

	body, err := proto.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("protocol: marshal ContractDataRequest: %w", err)
	}
	return FrameProto(MsgReqContractData, body), nil
}
