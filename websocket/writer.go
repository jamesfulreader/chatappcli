package websocket

import (
	"crypto/rand"
	"encoding/binary"
	"io"
)

func (c *Conn) WriteFrame(frame *Frame) error {
	header := make([]byte, 2)

	if frame.Fin {
		header[0] |= 0x80
	}
	if frame.Rsv1 {
		header[0] |= 0x40
	}
	if frame.Rsv2 {
		header[0] |= 0x20
	}
	if frame.Rsv3 {
		header[0] |= 0x10
	}
	header[0] |= byte(frame.Opcode)

	payloadLen := len(frame.Payload)
	switch {
	case payloadLen <= 125:
		header[1] = byte(payloadLen)
	case payloadLen <= 65535:
		header[1] = 126
	default:
		header[1] = 127
	}

	// If the frame should be masked, set mask bit
	if frame.Masked {
		header[1] |= 0x80
	}

	if _, err := c.Writer.Write(header); err != nil {
		return err
	}

	switch {
	case payloadLen > 65535:
		lenBytes := make([]byte, 8)
		binary.BigEndian.PutUint64(lenBytes, uint64(payloadLen))
		if _, err := c.Writer.Write(lenBytes); err != nil {
			return err
		}
	case payloadLen > 125:
		lenBytes := make([]byte, 2)
		binary.BigEndian.PutUint16(lenBytes, uint16(payloadLen))
		if _, err := c.Writer.Write(lenBytes); err != nil {
			return err
		}
	}

	// If masked, write mask and masked payload
	if frame.Masked {
		// generate mask if not already present
		if frame.Mask == [4]byte{} {
			if _, err := io.ReadFull(rand.Reader, frame.Mask[:]); err != nil {
				return err
			}
		}
		if _, err := c.Writer.Write(frame.Mask[:]); err != nil {
			return err
		}
		// send masked payload
		masked := make([]byte, payloadLen)
		for i := 0; i < payloadLen; i++ {
			masked[i] = frame.Payload[i] ^ frame.Mask[i%4]
		}
		if _, err := c.Writer.Write(masked); err != nil {
			return err
		}
	} else {
		// unmasked: write payload directly
		if _, err := c.Writer.Write(frame.Payload); err != nil {
			return err
		}
	}

	if flusher, ok := c.Writer.(interface{ Flush() error }); ok {
		return flusher.Flush()
	}
	return nil
}

func (c *Conn) WriteText(message string) error {
	frame := &Frame{
		Fin:     true,
		Opcode:  OpText,
		Masked:  false, // servers MUST NOT mask outgoing frames
		Payload: []byte(message),
	}
	return c.WriteFrame(frame)
}

func (c *Conn) WritePing() error {
	frame := &Frame{
		Fin:     true,
		Opcode:  OpPing,
		Masked:  false,
		Payload: []byte("ping"),
	}
	return c.WriteFrame(frame)
}

func (c *Conn) WritePong() error {
	frame := &Frame{
		Fin:     true,
		Opcode:  OpPong,
		Masked:  false,
		Payload: []byte("pong"),
	}
	return c.WriteFrame(frame)
}
