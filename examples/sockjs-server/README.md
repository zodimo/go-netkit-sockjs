# SockJS Server Example

This is a simple SockJS server implementation for testing the go-netkit SockJS client. It provides a basic echo server that responds to client messages and sends periodic heartbeats.

## Features

- WebSocket-based SockJS server
- Echo functionality (responds with the same message)
- Periodic heartbeat messages
- Web interface for testing

## Requirements

- Go 1.18 or higher
- github.com/igm/sockjs-go/v3 library

## Installation

1. Install the required dependencies:

```bash
go mod download
```

## Usage

1. Start the server:

```bash
go run main.go
```

2. The server will start on http://localhost:8081
   - WebSocket endpoint: ws://localhost:8081/sockjs/websocket

3. You can test the server using:
   - The included web interface at http://localhost:8081/
   - The go-netkit SockJS client example
   - Any SockJS client library

## Web Interface

The included web interface allows you to:

- Connect to the SockJS server
- Send messages
- View received messages
- Disconnect from the server

## Server Behavior

- When a client connects, it receives a welcome message
- The server echoes back any message received from clients
- Every 10 seconds, the server sends a heartbeat message
- All connections and messages are logged to the console

## Testing with go-netkit SockJS Client

To test with the go-netkit SockJS client example:

1. Start this server
2. Run the go-netkit SockJS client example pointing to ws://localhost:8081/sockjs/websocket
3. The client and server should establish a connection and be able to exchange messages
