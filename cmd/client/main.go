package main

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"

	"github.com/jamesfulreader/chatappcli/websocket"
)

const websocketGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

func main() {
	conn, err := net.Dial("tcp", "localhost:8080")
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	if err := performHandshake(conn); err != nil {
		log.Fatalf("Handshake failed for client: %v", err)
	}
	fmt.Println("websocket handshake successful connected to chat!")

	wsConn := &websocket.Conn{
		Reader: websocket.NewConnection(conn),
		Writer: websocket.NewConnection(conn),
	}

	go readServerMessages(wsConn)

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter message: ")
	for scanner.Scan() {
		text := scanner.Text()
		if err := wsConn.WriteText(text); err != nil {
			log.Printf("Error sending message: %v", err)
			break
		}
		fmt.Print("Enter message: ")
	}
}

func performHandshake(conn net.Conn) error {
	keyBytes := make([]byte, 16)
	rand.Read(keyBytes)
	clientKey := base64.StdEncoding.EncodeToString(keyBytes)

	hash := sha1.New()
	hash.Write([]byte(clientKey + websocketGUID))
	expectedAccept := base64.StdEncoding.EncodeToString(hash.Sum(nil))

	req, _ := http.NewRequest("GET", "http://localhost:8080/ws", nil)
	req.Header.Set("Host", "localhost:8080")
	req.Header.Set("Upgrade", "websocket")
	req.Header.Set("Connection", "Upgrade")
	req.Header.Set("Sec-WebSocket-Key", clientKey)
	req.Header.Set("Sec-WebSocket-Version", "13")
	req.Write(conn)

	resp, err := http.ReadResponse(bufio.NewReader(conn), req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// Validate the response
	if resp.StatusCode != http.StatusSwitchingProtocols {
		return fmt.Errorf("expected status 101, got %d", resp.StatusCode)
	}
	if !strings.EqualFold(resp.Header.Get("Upgrade"), "websocket") {
		return fmt.Errorf("bad upgrade header")
	}
	if !strings.EqualFold(resp.Header.Get("Connection"), "Upgrade") {
		return fmt.Errorf("bad connection header")
	}
	if resp.Header.Get("Sec-WebSocket-Accept") != expectedAccept {
		return fmt.Errorf("incorrect accept key")
	}

	return nil
}

func readServerMessages(conn *websocket.Conn) {
	for {
		frame, err := conn.ReadFrame()
		if err != nil {
			if err == io.EOF {
				fmt.Println("server closed connection")
				os.Exit(0)
			}
			log.Printf("Read error: %v", err)
			return
		}
		fmt.Printf("\nReceived: %s\nEnter message: ", string(frame.Payload))
	}
}
