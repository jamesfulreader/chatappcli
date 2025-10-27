# Go WebSocket Chat CLI

A command-line (CLI) chat application built from the ground up in Go. This project features a custom, from-scratch implementation of the WebSocket protocol (**RFC 6455**) using only the Go standard library.

![Go Version](https://img.shields.io/badge/Go-1.22%2B-blue.svg)
![License](https://img.shields.io/badge/License-MIT-green.svg)

## Why This Project?

The primary goal of this project was to gain a deep, low-level understanding of the WebSocket protocol by moving beyond third-party libraries like `gorilla/websocket`. By handling the HTTP upgrade handshake, data framing, masking, and opcodes directly, I was able to learn how real-time, bidirectional communication works under the hood.

## Key Features

- **From-Scratch WebSocket Implementation**: No external WebSocket libraries were used. The entire protocol is handled by custom code in the `websocket/` package.
- **Multi-Client Hub**: A central hub manages all connected clients, broadcasting messages to everyone in the chat room concurrently.
- **Concurrent I/O**: Each client connection is handled in its own set of goroutines for non-blocking reading and writing.
- **Simple Command-Line Interface**: A clean and simple CLI for both the server and the clients.

## How to Run

You will need at least two terminal windows: one for the server and one for each client.

#### Prerequisites

- Go 1.22 or newer installed.

### 1. Start the Server

In your first terminal, navigate to the project root and run:

```bash
go run main.go
```

You should see the message: `Chat server starting on :8080`.

### 2. Start a Client

Open a **new terminal window**. Navigate to the same project root and run:

```bash
go run cmd/client/main.go
```

You should see: `WebSocket handshake successful! Connected to chat.`.

### 3. Chat!

Open a third, fourth, or fifth terminal and run the client command in each. Messages sent from any client will be broadcast to all other clients.

## Project Structure

```
chatappcli/
├── main.go               # The main chat server application
├── hub/                  # Manages clients and message broadcasting
│   ├── client.go
│   └── hub.go
├── cmd/
│   └── client/
│       └── main.go       # The client-side CLI application
└── websocket/            # The custom WebSocket protocol implementation
    ├── connection.go     # Core connection logic with ReadFrame/WriteFrame
    ├── frame.go          # Defines the WebSocket frame struct and opcodes
    └── handshake.go      # Handles the HTTP Upgrade handshake
```

## License

This project is licensed under the MIT License.
