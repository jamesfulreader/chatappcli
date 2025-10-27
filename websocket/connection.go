package websocket

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
)

type Connection struct {
	conn net.Conn
	rw   *bufio.ReadWriter // Use a single ReadWriter
}

func HijackConnection(w http.ResponseWriter, r *http.Request) (*Connection, error) {
	hijacker, ok := w.(http.Hijacker)
	if !ok {
		return nil, fmt.Errorf("response writer does not support hijacking")
	}

	conn, rw, err := hijacker.Hijack()
	if err != nil {
		return nil, fmt.Errorf("hijack failed: %v", err)
	}

	return &Connection{
		conn: conn,
		rw:   rw, // Store the single ReadWriter
	}, nil
}

func NewConnection(conn net.Conn) *Connection {
	rw := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))
	return &Connection{
		conn: conn,
		rw:   rw,
	}
}

func (c *Connection) Read(p []byte) (int, error) {
	return c.rw.Read(p)
}

func (c *Connection) Write(p []byte) (int, error) {
	n, err := c.rw.Write(p)
	if err != nil {
		return n, err
	}
	// Flush the buffer to ensure the data is sent over the network.
	return n, c.rw.Flush()
}

func (c *Connection) Close() error {
	return c.conn.Close()
}

func (c *Connection) RemoteAddr() net.Addr {
	return c.conn.RemoteAddr()
}
