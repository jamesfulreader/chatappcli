package websocket

import (
	"context"
	"fmt"
	"time"
	"unicode/utf8"
)

func PrintFrameDebug(frame *Frame) {
	fmt.Printf("Frame Debug:\n")
	fmt.Printf("  FIN: %v\n", frame.Fin)
	fmt.Printf("  RSV: [%v,%v,%v]\n", frame.Rsv1, frame.Rsv2, frame.Rsv3)
	fmt.Printf("  Opcode: %v (%s)\n", frame.Opcode, opcodeToString(frame.Opcode))
	fmt.Printf("  Masked: %v\n", frame.Masked)
	if frame.Masked {
		fmt.Printf("  Mask: %x\n", frame.Mask)
	}
	fmt.Printf("  Payload Length: %d\n", len(frame.Payload))
	fmt.Printf("  Payload (hex): %x\n", frame.Payload)

	// Only print textual payload when this is a text frame and the payload is valid UTF-8.
	if frame.Opcode == OpText && utf8.Valid(frame.Payload) {
		fmt.Printf("  Payload (text): %s\n", string(frame.Payload))
	} else if frame.Opcode == OpText {
		fmt.Printf("  Payload (text): <invalid UTF-8, omitted>\n")
	}
}

func opcodeToString(opcode Opcode) string {
	switch opcode {
	case OpContinuation:
		return "Continuation"
	case OpText:
		return "Text"
	case OpBinary:
		return "Binary"
	case OpClose:
		return "Close"
	case OpPing:
		return "Ping"
	case OpPong:
		return "Pong"
	default:
		return fmt.Sprintf("Unknown(%d)", opcode)
	}
}

// IsControlFrame checks if the opcode is for a control frame
func IsControlFrame(opcode Opcode) bool {
	return opcode >= OpClose
}

// ValidateOpcode checks if the opcode is valid
func ValidateOpcode(opcode Opcode) bool {
	return opcode <= OpBinary || (opcode >= OpClose && opcode <= OpPong)
}

// KeepAlive sends periodic ping frames to keep connection alive.
// It now accepts a context so the caller can stop the keep-alive loop.
func KeepAlive(ctx context.Context, conn *Conn, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := conn.WritePing(); err != nil {
				fmt.Printf("Keep-alive ping failed: %v\n", err)
				return
			}
		}
	}
}
