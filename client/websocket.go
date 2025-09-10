package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"

	"github.com/coder/websocket"
	"github.com/dchest/uniuri"
	"github.com/zodimo/go-netkit"
)

type websocketConnector struct {
	baseURL   string
	url       string
	header    http.Header
	serverID  string
	sessionID string
}

func NewWebsocketConnector(baseURL string, header http.Header) netkit.Connector {
	serverID := paddedRandomIntn(999)
	sessionID := uniuri.New()

	url := baseURL + "/" + serverID + "/" + sessionID + "/websocket"
	fmt.Printf("NewWebsocketConnector: %s\n", url)

	return &websocketConnector{baseURL: baseURL, url: url, header: header, serverID: serverID, sessionID: sessionID}
}

func (c *websocketConnector) Connect(ctx context.Context) (netkit.TransportReceiver, error) {
	conn, _, err := websocket.Dial(ctx, c.url, &websocket.DialOptions{
		HTTPHeader: c.header,
	})

	if err != nil {
		return nil, err
	}

	// Create a ReadWriteCloser adapter for the websocket connection
	return netkit.FromReaderWriteCloser(ctx, newWebsocketReadWriteCloser(conn)), nil
}

// websocketReadWriteCloser adapts a websocket.Conn to io.ReadWriteCloser interface
type websocketReadWriteCloser struct {
	conn     *websocket.Conn
	readMux  sync.Mutex
	writeMux sync.Mutex
	closeMux sync.Mutex
	closed   bool
}

// newWebsocketReadWriteCloser creates a new websocketReadWriteCloser
func newWebsocketReadWriteCloser(conn *websocket.Conn) io.ReadWriteCloser {
	return &websocketReadWriteCloser{conn: conn}
}

// Read implements io.Reader interface
func (w *websocketReadWriteCloser) Read(p []byte) (n int, err error) {
	fmt.Printf("websocketReadWriteCloser Read\n")

	// Check if connection is closed
	w.closeMux.Lock()
	if w.closed {
		w.closeMux.Unlock()
		return 0, io.EOF
	}
	w.closeMux.Unlock()

	// Lock read operations only
	w.readMux.Lock()
	defer w.readMux.Unlock()

	// Read a message from the websocket
	msgType, reader, err := w.conn.Reader(context.Background())
	if err != nil {
		return 0, err
	}

	// We only handle binary and text messages
	if msgType != websocket.MessageBinary && msgType != websocket.MessageText {
		return 0, nil
	}

	// Read the message into the provided buffer
	return reader.Read(p)
}

// Write implements io.Writer interface
func (w *websocketReadWriteCloser) Write(p []byte) (n int, err error) {
	fmt.Printf("websocketReadWriteCloser Write\n")

	// Check if connection is closed
	w.closeMux.Lock()
	if w.closed {
		w.closeMux.Unlock()
		return 0, io.ErrClosedPipe
	}
	w.closeMux.Unlock()

	// Lock write operations only
	w.writeMux.Lock()
	defer w.writeMux.Unlock()

	// Get a writer for the message
	writer, err := w.conn.Writer(context.Background(), websocket.MessageBinary)
	if err != nil {
		return 0, err
	}

	// Write the message
	fmt.Printf("websocketReadWriteCloser Write writing: %s\n", string(p))
	n, err = writer.Write(p)
	if err != nil {
		fmt.Printf("websocketReadWriteCloser Write: %v\n", err)
		return n, err
	}
	fmt.Printf("websocketReadWriteCloser Write done: %d\n", n)

	// Close the writer to send the message
	err = writer.Close()
	return n, err
}

// Close implements io.Closer interface
func (w *websocketReadWriteCloser) Close() error {
	// Lock close operations and set closed flag
	w.closeMux.Lock()
	defer w.closeMux.Unlock()

	if w.closed {
		return nil // Already closed
	}
	w.closed = true

	// Close the websocket connection
	return w.conn.Close(websocket.StatusNormalClosure, "connection closed")
}
