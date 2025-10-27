package hub

import (
	"bytes"
	"fmt"

	"github.com/jamesfulreader/chatappcli/websocket"
)

type Client struct {
	hub  *Hub
	conn *websocket.Connection
	send chan []byte
}

func NewClient(hub *Hub, conn *websocket.Connection) *Client {
	return &Client{
		hub:  hub,
		conn: conn,
		send: make(chan []byte, 256),
	}
}

func (c *Client) ReadPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	wsConn := &websocket.Conn{
		Reader: c.conn,
		Writer: c.conn,
	}

	for {
		var messageBuffer bytes.Buffer
		var finalOpcode websocket.Opcode

		for {
			frame, err := wsConn.ReadFrame()
			if err != nil {
				fmt.Printf("Error reading frame: %v\n", err)
				break
			}

			if finalOpcode == 0 {
				finalOpcode = frame.Opcode
			}

			messageBuffer.Write(frame.Payload)

			if frame.Fin {
				break
			}
		}

		if finalOpcode == websocket.OpClose {
			break
		}

		if messageBuffer.Len() > 0 && (finalOpcode == websocket.OpText || finalOpcode == websocket.OpBinary) {
			c.hub.broadcast <- messageBuffer.Bytes()
		}
	}
}

func (c *Client) WritePump() {
	defer func() {
		c.conn.Close()
	}()
	wsConn := &websocket.Conn{
		Reader: c.conn,
		Writer: c.conn,
	}

	for message := range c.send {
		if err := wsConn.WriteText(string(message)); err != nil {
			fmt.Printf("error writing text: %v\n", err)
			return
		}

	}

}
