package websocket

import (
	"encoding/binary"
	"fmt"
	"io"
)

func (c *Conn) ReadFrame() (*Frame, error) {
	frame := &Frame{}

	headerBytes := make([]byte, 2)

	_, err := io.ReadFull(c.Reader, headerBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to read frame header: %v", err)
	}

	frame.Fin = (headerBytes[0] & 0x80) != 0
	frame.Rsv1 = (headerBytes[0] & 0x40) != 0
	frame.Rsv2 = (headerBytes[0] & 0x20) != 0
	frame.Rsv3 = (headerBytes[0] & 0x10) != 0
	frame.Opcode = Opcode(headerBytes[0] & 0x0F)

	frame.Masked = (headerBytes[1] & 0x80) != 0
	payloadLen := uint64(headerBytes[1] & 0x7f)

	switch payloadLen {
	case 126:
		// 16-bit length
		lenBytes := make([]byte, 2)
		if _, err := io.ReadFull(c.Reader, lenBytes); err != nil {
			return nil, fmt.Errorf("failed to read 16-bit length: %v", err)
		}
		payloadLen = uint64(binary.BigEndian.Uint16(lenBytes))
	case 127:
		// 64-bit length
		lenBytes := make([]byte, 8)
		if _, err := io.ReadFull(c.Reader, lenBytes); err != nil {
			return nil, fmt.Errorf("failed to read 64-bit length: %v", err)
		}
		payloadLen = binary.BigEndian.Uint64(lenBytes)
	}

	// Read masking key if present
	if frame.Masked {
		maskBytes := make([]byte, 4)
		if _, err := io.ReadFull(c.Reader, maskBytes); err != nil {
			return nil, fmt.Errorf("failed to read masking key: %v", err)
		}
		copy(frame.Mask[:], maskBytes)
	}

	// Read payload
	frame.Payload = make([]byte, payloadLen)
	if _, err := io.ReadFull(c.Reader, frame.Payload); err != nil {
		return nil, fmt.Errorf("failed to read payload: %v", err)
	}

	// Unmask payload if necessary
	if frame.Masked {
		for i := range frame.Payload {
			frame.Payload[i] ^= frame.Mask[i%4]
		}
	}

	return frame, nil
}
