# Netkit Sockjs

# Tech stack
- golang  +1.24
- github.com/zodimo/go-netkit


# SockJS Client Reference Implementation

This example demonstrates how to use the go-netkit library with SockJS to create a client that connects to a SockJS server.

## Architecture

The following diagram shows the architecture of the SockJS client implementation:

```mermaid
graph TD
    Client[SockJS Client Application] --> Connector[SockJS Connector]
    Connector --> WebSocketConnector["WebSocket Connector<br/>(websocketConnector)"]
    
    subgraph "SockJS Client"
        WebSocketConnector --> WebSocketConn["WebSocket Connection<br/>(websocket.Conn)"]
        WebSocketConn --> RWCAdapter["ReadWriteCloser Adapter<br/>(websocketReadWriteCloser)"]
        RWCAdapter --> TransportReceiver["Transport Receiver<br/>(netkit.TransportReceiver)"]
    end
    
    TransportReceiver --> Stack["Middleware Stack<br/>(netkit.Stack)"]
    
    subgraph "Middleware Stack"
        Stack --> SockJSMiddleware["SockJS Protocol Middleware<br/>(SockJsProtocolMiddleware)"]
        SockJSMiddleware --> StateMachine["SockJS State Machine<br/>(mealy.Machine)"]
        SockJSMiddleware --> LoggingMiddleware["Logging Middleware"]
        LoggingMiddleware --> BaseHandler["Base Handler<br/>(netkit.TransportHandler)"]
    end
    
    StateMachine --> States["States:<br/>connecting, open, closing, closed"]
    StateMachine --> Actions["Actions:<br/>open, heartbeat, message, close"]
    
    BaseHandler --> OnOpen["OnOpen(conn)"]
    BaseHandler --> OnMessage["OnMessage(message)"]
    BaseHandler --> OnClose["OnClose(code, reason)"]
    BaseHandler --> OnError["OnError(err)"]
    
    SockJSMiddleware --> SockJSFrames["SockJS Frames<br/>(message, open, close, heartbeat)"]
```

## Overview

This reference implementation shows:

1. How to create a SockJS client using go-netkit
2. How to set up the middleware stack for SockJS protocol handling
3. How to send and receive messages through a SockJS connection
4. How to handle connection lifecycle events

## Components

- **SockJS Client**: Uses WebSocket as the transport mechanism to connect to a SockJS server
- **Middleware Stack**: Processes incoming and outgoing messages
  - SockJS Protocol Middleware: Handles the SockJS protocol framing
  - Logging Middleware: Logs connection events and messages
- **Base Handler**: Processes the actual application messages

## Usage

1. Make sure you have a SockJS server running (the example uses `ws://localhost:8081/sockjs/websocket`)
2. Run the example:

```bash
go run main.go
```

3. The client will:
   - Connect to the SockJS server
   - Send a test message every 5 seconds
   - Log all received messages

## Key Concepts

### SockJS Client Creation

```go
// Create a connector for WebSocket transport
connector := client.NewWebsocketConnector(serverURL, headers)
sockjsClient := client.NewClient(connector)

// Connect to the SockJS server
receiver, err := sockjsClient.Connect(ctx)
```

### Middleware Stack Setup

```go
// Create a middleware stack
stack := netkit.NewStack()

// Add SockJS protocol middleware
sockjsMiddleware, err := client.NewSockJsProtocolMiddleware()
stack.Use(sockjsMiddleware)

// Add logging middleware
stack.Use(loggingMiddleware)

// Set the base handler
stack.Handler(baseHandler)
```

### Sending Messages

```go
// Get the WriteCloser from the handler to send messages
writer := stack.AsWriteCloser()
if writer != nil {
    _, err := writer.Write([]byte(message))
    if err != nil {
        fmt.Printf("Error sending message: %v\n", err)
    }
}
```

## Customization

You can customize this reference implementation by:

1. Changing the server URL to point to your SockJS server
2. Adding additional middleware for authentication, encryption, etc.
3. Implementing custom message handling logic in the base handler
4. Modifying the message sending pattern to suit your application needs

## Dependencies

- github.com/zodimo/go-netkit
- github.com/coder/websocket
- github.com/zodimo/go-mealy
