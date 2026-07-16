package transport

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/Oyal2/IBGO/internal/protocol"
)

// performHandshake executes the v100+ TWS API connection handshake.
//
// The handshake consists of three phases:
//
//  1. Client sends:  "API\0" prefix (raw, no length frame).
//  2. Client sends:  framed version range "v{min}..{max}" (length-prefixed).
//  3. Server responds: framed message containing [serverVersion, connectionTime].
//
// After the handshake, the client sends a startAPI message with the clientID
// to complete the connection. IB Gateway then responds with managedAccounts
// and nextValidId, but those are handled by the dispatcher — not here.
//
// connectOptions, when non-empty, is appended to the version range with a
// space separator (e.g. "v100..176 +PACEAPI"), and optionalCapabilities is
// forwarded in the startAPI message — both mirroring the official client.
//
// Returns the negotiated server version and the connection time string.
func performHandshake(ctx context.Context, conn net.Conn, clientID int, connectOptions, optionalCapabilities string) (int, string, error) {
	// Apply context deadline to the socket for the entire handshake.
	if deadline, ok := ctx.Deadline(); ok {
		err := conn.SetDeadline(deadline)
		if err != nil {
			return 0, "", fmt.Errorf("issue with setting deadline: %w", err)
		}
		defer func() {
			err := conn.SetDeadline(time.Time{}) // Clear deadline after handshake.
			if err != nil {
				slog.Error("failed to clear deadline", "error", err)
			}
		}()
	}

	// --- Phase 1: Send "API\0" prefix ---
	//
	// This is sent raw (not length-framed). It tells IB Gateway that this
	// is an API client, not a TWS-to-TWS connection.
	apiPrefix := []byte("API\x00")
	if _, err := conn.Write(apiPrefix); err != nil {
		return 0, "", fmt.Errorf("write API prefix: %w", err)
	}

	// --- Phase 2: Send version range ---
	//
	// Format: length-prefixed string "v{min}..{max}"
	// Example: "v100..176"
	versionRange := fmt.Sprintf("v%d..%d", protocol.MinClientVer, protocol.MaxClientVer)
	if connectOptions != "" {
		versionRange += " " + connectOptions
	}
	if err := writeFramed(conn, []byte(versionRange)); err != nil {
		return 0, "", fmt.Errorf("write version range: %w", err)
	}

	// --- Phase 3: Read server response ---
	//
	// Server replies with a length-framed message containing:
	//   field[0] = server version (int as string)
	//   field[1] = connection time (string, e.g., "20240115 12:34:56 EST")
	resp, err := readFramed(conn)
	if err != nil {
		return 0, "", fmt.Errorf("read handshake response: %w", err)
	}

	serverVer, connTime, err := parseHandshakeResponse(resp)
	if err != nil {
		return 0, "", fmt.Errorf("parse handshake response: %w", err)
	}

	if serverVer < protocol.MinClientVer {
		return 0, "", fmt.Errorf("server version %d below minimum %d", serverVer, protocol.MinClientVer)
	}

	// --- Phase 4: Send startAPI ---
	//
	// This tells IB Gateway which clientID we're connecting as.
	// After this, IB sends managedAccounts and nextValidId.
	if err := sendStartAPI(conn, serverVer, clientID, optionalCapabilities); err != nil {
		return 0, "", fmt.Errorf("send startAPI: %w", err)
	}

	return serverVer, connTime, nil
}

// sendStartAPI sends the startAPI message to IB Gateway/TWS.
//
// At/above MIN_SERVER_VER_PROTOBUF_REST_MESSAGES_3 (213) this is protobuf-
// encoded (client_utils.createStartApiRequestProto / client.py startApi's
// inline `if self.useProtoBuf(OUT.START_API):` check — unlike every other
// protobuf-gated message, startApi carries no reqId field). FrameProto
// already produces a complete length-prefixed frame identical in shape to
// writeFramed's output, so the protobuf branch writes it directly.
//
// Legacy wire format (framed):
//
//	field[0] = MsgStartAPI (71)
//	field[1] = version (2)
//	field[2] = clientID
//	field[3] = optionalCapabilities
func sendStartAPI(conn net.Conn, serverVersion, clientID int, optionalCapabilities string) error {
	if serverVersion >= protocol.MinServerVerProtobufRestMessages3 {
		frame, err := protocol.EncodeStartApiProto(clientID, optionalCapabilities)
		if err != nil {
			return err
		}
		_, err = conn.Write(frame)
		return err
	}

	e := protocol.NewEncoder()
	e.Int(protocol.MsgStartAPI)
	e.Int(2) // startAPI version
	e.Int(clientID)
	e.String(optionalCapabilities)

	return writeFramed(conn, e.Bytes())
}

// ---------------------------------------------------------------------------
// Wire format helpers
// ---------------------------------------------------------------------------

// writeFramed writes a length-prefixed message to the connection.
// Format: [4-byte big-endian length][payload]
func writeFramed(conn net.Conn, payload []byte) error {
	frame := make([]byte, 4+len(payload))
	binary.BigEndian.PutUint32(frame[:4], uint32(len(payload)))
	copy(frame[4:], payload)

	_, err := conn.Write(frame)
	return err
}

// readFramed reads a single length-prefixed message from the connection.
// Returns the payload without the length prefix.
func readFramed(conn net.Conn) ([]byte, error) {
	header := make([]byte, 4)
	if _, err := io.ReadFull(conn, header); err != nil {
		return nil, fmt.Errorf("read length: %w", err)
	}

	msgLen := int(binary.BigEndian.Uint32(header))
	if msgLen <= 0 || msgLen > 10*1024*1024 {
		return nil, fmt.Errorf("invalid message length: %d", msgLen)
	}

	payload := make([]byte, msgLen)
	if _, err := io.ReadFull(conn, payload); err != nil {
		return nil, fmt.Errorf("read payload (%d bytes): %w", msgLen, err)
	}

	return payload, nil
}

// parseHandshakeResponse extracts the server version and connection time
// from the handshake response payload. Fields are NUL-delimited.
func parseHandshakeResponse(data []byte) (int, string, error) {
	// Split on NUL delimiter and filter out empty trailing fields.
	parts := strings.Split(string(data), "\x00")

	var fields []string
	for _, p := range parts {
		if p != "" {
			fields = append(fields, p)
		}
	}

	if len(fields) < 2 {
		return 0, "", fmt.Errorf("expected at least 2 fields, got %d", len(fields))
	}

	serverVer, err := strconv.Atoi(fields[0])
	if err != nil {
		return 0, "", fmt.Errorf("parse server version %q: %w", fields[0], err)
	}

	connTime := fields[1]

	return serverVer, connTime, nil
}
