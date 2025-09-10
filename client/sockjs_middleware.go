package client

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/zodimo/go-mealy/mealy"
	"github.com/zodimo/go-netkit"
	"github.com/zodimo/go-netkit/cbio"
)

var _ netkit.TransportHandler = (*SockJsProtocolMiddleware)(nil)

type SockJsProtocolMiddleware struct {
	conn                  cbio.WriteCloser
	machine               mealy.Continuation
	next                  netkit.TransportHandler
	mutex                 sync.Mutex
	lastHeartbeatSent     time.Time
	lastHeartbeatReceived time.Time
	heartbeatInterval     time.Duration
	isLockedFrom          string
}

func NewSockJsProtocolMiddleware(heartbeatInterval time.Duration) (netkit.Middleware, error) {
	machine, err := NewSockJSMachine()
	if err != nil {
		return nil, fmt.Errorf("failed to create SockJS machine: %w", err)
	}
	sockjsmw := &SockJsProtocolMiddleware{machine: machine, heartbeatInterval: heartbeatInterval}
	return func(next netkit.TransportHandler) netkit.TransportHandler {
		fmt.Printf("NewSockJsProtocolMiddleware called\n")
		sockjsmw.SetNext(next)
		return sockjsmw
	}, nil
}

func (m *SockJsProtocolMiddleware) SetNext(next netkit.TransportHandler) {
	m.lockFrom("SetNext")
	defer m.unlock()
	m.next = next
}

func (m *SockJsProtocolMiddleware) OnOpen(conn cbio.WriteCloser) {
	if conn != nil {
		fmt.Printf("SockJsProtocolMiddleware OnOpen, setting transport connection\n")
		m.lockFrom("OnOpen")
		m.conn = conn
		m.unlock()

	} else {
		fmt.Printf("ERROR SockJsProtocolMiddleware OnOpen: Connection is nil\n")
		panic(NewConnectionNotSetError())
	}

}

func (m *SockJsProtocolMiddleware) OnMessage(message []byte) {
	if m.conn == nil {
		fmt.Printf("ERROR SockJsProtocolMiddleware OnMessage: Connection is nil\n")
		panic(NewConnectionNotSetError())
	}
	// process sockjs frame
	// if m.machine.CanStep(mealy.Action(OutputSendMessage)) {

	parsedFrame, err := ParseSingleFrame(message)
	if err != nil {
		m.next.OnError(err)
		return
	}
	switch parsedFrame.GetType() {
	case FrameOpen:
		fmt.Printf("SockJsProtocolMiddleware OnMessage: FrameOpen, %s\n", string(parsedFrame.GetPayloadBytes()))
		machineContinuation := m.machine
		outputAction, machineContinuation, err := machineContinuation.GetMachine().Step(ActionOpen)
		if err != nil {
			m.next.OnError(err)
			return
		}
		m.machine = machineContinuation
		fmt.Printf("SockJsProtocolMiddleware OnMessage: FrameOpen, machine output: %v\n", outputAction)
		if outputAction == OutputSendOpen {
			m.next.OnOpen(m.asWriteCloser())
		}
	case FrameClose:
		fmt.Printf("SockJsProtocolMiddleware OnMessage: FrameClose, %s\n", string(parsedFrame.GetPayloadBytes()))
	case FrameArray:
		fmt.Printf("SockJsProtocolMiddleware OnMessage: FrameArray, %s\n", string(parsedFrame.GetPayloadBytes()))
		// unwrap and propagate the messages
	case FrameHeartbeat:
		m.onHeartbeat()
	default:
		fmt.Printf("SockJsProtocolMiddleware OnMessage: Unknown Frame Type: %s\n", parsedFrame.GetType())
	}

}

func (m *SockJsProtocolMiddleware) OnClose(code int, reason string) {
	//  the is called when the underlying connection is closed

	machineContinuation := m.machine

	output, machineContinuation := machineContinuation.GetMachine().StepUnsafe(ActionClose)
	m.mutex.Lock()
	m.machine = machineContinuation
	m.mutex.Unlock()

	fmt.Printf("SockJsProtocolMiddleware OnClose, machine output: %s\n", output)
	if output == OutputSendClose {
		m.doClose(code, reason)
	}
	// noop

}
func (m *SockJsProtocolMiddleware) doClose(code int, reason string) {
	m.next.OnClose(code, reason)
	if m.conn == nil {
		fmt.Printf("ERROR SockJsProtocolMiddleware doClose: Connection is nil\n")
		return
	}
	err := m.conn.Close(cbio.WithCloseTimeout(10 * time.Second))
	if err != nil {
		fmt.Printf("ERROR SockJsProtocolMiddleware doClose: Error closing connection: %v\n", err)
	}
}

func (m *SockJsProtocolMiddleware) OnError(err error) {
	// depending on the error..

	m.next.OnError(err)
}

func (m *SockJsProtocolMiddleware) onHeartbeat() {
	m.lockFrom("onHeartbeat")
	fmt.Printf("SockJsProtocolMiddleware onHeartbeat, since last heartbeat: %f\n", time.Since(m.lastHeartbeatReceived).Seconds())
	m.lastHeartbeatReceived = time.Now()
	m.unlock()
}
func (m *SockJsProtocolMiddleware) sendHeartbeat() error {
	// websocket dont need to send heartbeat
	if m.conn == nil {
		fmt.Printf("ERROR SockJsProtocolMiddleware sendHeartbeat: Connection is nil\n")
		return NewConnectionNotSetError()
	}
	// Generate heartbeat frame
	heartbeatFrame := NewHeartbeatFrame()
	m.lockFrom("sendHeartbeat")
	m.lastHeartbeatSent = time.Now()
	m.unlock()

	errorChan := make(chan error)

	// Serialize and send
	writeHandler := cbio.NewWriterHandler(
		func(n int) {
			log.Printf("SockJsProtocolMiddleware sendHeartbeat: heartbeat frame sent: %d\n", n)
			errorChan <- nil
		},
		func(err error) {
			log.Printf("SockJsProtocolMiddleware sendHeartbeat: error sending heartbeat frame: %v\n", err)
			errorChan <- err
		},
	)
	cbCtx, err := m.conn.Write(heartbeatFrame.GetPayloadBytes(), writeHandler, cbio.WithWriteTimeout(10*time.Second))
	if err != nil {
		return err
	}
	<-cbCtx.Done()
	err = <-errorChan
	if err != nil {
		return err
	}
	return nil
}

func (m *SockJsProtocolMiddleware) lockFrom(from string) {
	fmt.Printf("SockJsProtocolMiddleware lockFrom: %s\n", from)
	m.mutex.Lock()
	m.isLockedFrom = from
}
func (m *SockJsProtocolMiddleware) unlock() {
	fmt.Printf("SockJsProtocolMiddleware unlock: %s\n", m.isLockedFrom)
	m.mutex.Unlock()
	m.isLockedFrom = ""
}
