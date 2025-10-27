package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/jamesfulreader/chatappcli/hub"
	"github.com/jamesfulreader/chatappcli/websocket"
)

func main() {
	h := hub.NewHub()
	go h.Run()

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		websocketHandler(w, r, h)
	})

	fmt.Println("WebSocket server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func websocketHandler(w http.ResponseWriter, r *http.Request, h *hub.Hub) {
	if !websocket.ValidateHandshake(r) {
		http.Error(w, "Invalid WebSocket handshake", http.StatusBadRequest)
		return
	}

	clientKey := r.Header.Get("Sec-WebSocket-Key")
	acceptKey := websocket.GenerateAcceptKey(clientKey)

	// Hijack connection before sending any response
	conn, err := websocket.HijackConnection(w, r)
	if err != nil {
		fmt.Printf("Hijack failed: %v\n", err)
		return
	}

	// Write the upgrade response directly to the raw connection
	upgradeResponse := fmt.Sprintf(
		"HTTP/1.1 101 Switching Protocols\r\n"+
			"Upgrade: websocket\r\n"+
			"Connection: Upgrade\r\n"+
			"Sec-WebSocket-Accept: %s\r\n"+
			"Sec-WebSocket-Version: 13\r\n"+
			"\r\n",
		acceptKey,
	)

	if _, err := conn.Write([]byte(upgradeResponse)); err != nil {
		fmt.Printf("Failed to write upgrade response: %v\n", err)
		conn.Close()
		return
	}

	client := hub.NewClient(h, conn)
	h.RegisterClient(client)
	go client.ReadPump()
	go client.WritePump()
	go handleWebSocketConnection(conn)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	html := `
    <!DOCTYPE html>
    <html>
    <head>
        <title>WebSocket Chat</title>
        <style>
            body { font-family: Arial, sans-serif; max-width: 800px; margin: 50px auto; padding: 20px; }
            #messages { border: 1px solid #ccc; height: 400px; overflow-y: scroll; padding: 10px; margin-bottom: 10px; }
            #messageInput { width: 70%; padding: 10px; }
            #sendButton { width: 25%; padding: 10px; }
            .message { margin: 5px 0; padding: 5px; background: #f0f0f0; border-radius: 3px; }
        </style>
    </head>
    <body>
        <h1>WebSocket Chat Room</h1>
        <div id="messages"></div>
        <input type="text" id="messageInput" placeholder="Type a message..." />
        <button id="sendButton">Send</button>
        <script>
            const ws = new WebSocket('ws://localhost:8080/ws');
            const messagesDiv = document.getElementById('messages');
            const messageInput = document.getElementById('messageInput');
            const sendButton = document.getElementById('sendButton');

            ws.onopen = () => {
                console.log('Connected!');
                addMessage('Connected to chat server');
            };

            ws.onmessage = (event) => {
                addMessage('Received: ' + event.data);
            };

            ws.onclose = () => {
                console.log('Disconnected');
                addMessage('Disconnected from server');
            };

            ws.onerror = (error) => {
                console.error('WebSocket error:', error);
                addMessage('Error: ' + error);
            };

            function addMessage(text) {
                const msgDiv = document.createElement('div');
                msgDiv.className = 'message';
                msgDiv.textContent = text;
                messagesDiv.appendChild(msgDiv);
                messagesDiv.scrollTop = messagesDiv.scrollHeight;
            }

            function sendMessage() {
                const message = messageInput.value.trim();
                if (message && ws.readyState === WebSocket.OPEN) {
                    ws.send(message);
                    addMessage('You: ' + message);
                    messageInput.value = '';
                }
            }

            sendButton.addEventListener('click', sendMessage);
            messageInput.addEventListener('keypress', (e) => {
                if (e.key === 'Enter') sendMessage();
            });
        </script>
    </body>
    </html>`
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func handleWebSocketConnection(hijackedConn *websocket.Connection) {
	defer hijackedConn.Close()

	wsConn := &websocket.Conn{
		Reader: hijackedConn,
		Writer: hijackedConn,
	}

	// Start keep-alive goroutine
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go websocket.KeepAlive(ctx, wsConn, 25*time.Second)

	// Main frame processing loop
	for {
		frame, err := wsConn.ReadFrame()
		if err != nil {
			if err == io.EOF {
				fmt.Println("Client disconnected")
			} else {
				fmt.Printf("Error reading frame: %v\n", err)
			}
			break
		}

		switch frame.Opcode {
		case websocket.OpText:
			message := string(frame.Payload)
			fmt.Printf("Received: %s\n", message)
			if err := wsConn.WriteText("Echo: " + message); err != nil {
				fmt.Printf("Error writing text: %v\n", err)
				return
			}
		case websocket.OpPing:
			fmt.Println("Received ping, sending pong")
			if err := wsConn.WritePong(); err != nil {
				fmt.Printf("Error writing pong: %v\n", err)
				return
			}
		case websocket.OpPong:
			fmt.Println("Received pong")
		case websocket.OpClose:
			fmt.Println("Client requested close")
			return
		default:
			fmt.Printf("Unhandled opcode: %v\n", frame.Opcode)
		}
	}
}
