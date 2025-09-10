package client

import (
	"context"
	"fmt"
	"time"

	"github.com/zodimo/go-netkit/cbio"
)

func (m *SockJsProtocolMiddleware) asWriteCloser() cbio.WriteCloser {
	return m
}

// closer interface
func (m *SockJsProtocolMiddleware) Close(options ...cbio.CloserOption) error {
	closerConfig := cbio.CloserConfig{}
	for _, option := range options {
		option(&closerConfig)
	}
	if m.conn == nil {
		fmt.Printf("ERROR SockJsProtocolMiddleware Close: Connection is nil\n")
		return NewConnectionNotSetError()
	}
	// if the connection is open, send close frame
	if m.machine.GetMachine().CurrentState() == SMOpen {
		// send close frame
		closeFrame, err := NewCloseFrame(1000, "Normal Closure")
		if err != nil {
			// this should never happen
			// log this error and force close
			fmt.Printf("SockJsProtocolMiddleware Error creating close frame: %v\n Closing connection\n", err)
			err = NewFrameCreationFailedError(FrameClose, []byte{}, err)
			m.next.OnError(err)
			return m.conn.Close(cbio.WithCloseTimeout(closerConfig.Timeout))
		}
		fmt.Printf("SockJsProtocolMiddleware Sending close frame\n")
		errorChan := make(chan error)
		writeHandler := cbio.NewWriterHandler(
			func(n int) {
				fmt.Printf("SockJsProtocolMiddleware Sending close frame: %d\n", n)
				errorChan <- nil
			},
			func(err error) {
				fmt.Printf("SockJsProtocolMiddleware Sending close frame: %v\n", err)
				errorChan <- err
			},
		)
		cbCtx, err := m.conn.Write(closeFrame.GetPayloadBytes(), writeHandler, cbio.WithWriteTimeout(10*time.Second))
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
	fmt.Printf("SockJsProtocolMiddleware Already closed\n")
	return nil
}

func (m *SockJsProtocolMiddleware) Write(p []byte, handler cbio.WriterHandler, options ...cbio.WriterOption) (cbio.CbContext, error) {
	writerConfig := cbio.DefaultWriterConfig()
	for _, option := range options {
		option(writerConfig)
	}
	writeCtx, writeCancel := context.WithCancel(context.Background())
	cbCtx := cbio.NewCbContext(cbio.CancelFunc(writeCancel), writeCtx.Done())

	if m.conn == nil {
		fmt.Printf("ERROR SockJsProtocolMiddleware Write: Connection is nil\n")
		return cbCtx, NewConnectionNotSetError()
	}

	// write the message to the machine
	machineContinuation := m.machine
	outputAction, machineContinuation, err := machineContinuation.GetMachine().Step(ActionMessage)
	if err != nil {
		//protocol error
		return cbCtx, err
	}
	fmt.Printf("SockJsProtocolMiddleware Machine Output: %s\n", string(outputAction))
	m.machine = machineContinuation
	sockjsFrame, err := NewMessageFrame([]string{string(p)})
	if err != nil {
		fmt.Printf("SockJsProtocolMiddleware Error creating message frame: %v\n", err)
		return cbCtx, NewFrameCreationFailedError(FrameArray, p, err)
	}
	fmt.Printf("SockJsProtocolMiddleware Sending message frame: %s\n", string(sockjsFrame.GetPayloadBytes()))

	return m.conn.Write(sockjsFrame.GetPayloadBytes(), handler, cbio.WithWriteTimeout(writerConfig.Timeout))
}
