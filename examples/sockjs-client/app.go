package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/zodimo/go-netkit"
	"github.com/zodimo/go-netkit/cbio"
)

var _ netkit.TransportHandler = (*Application)(nil)

// application now has a state tied to the connection
type Application struct {
	conn    cbio.WriteCloser
	ctx     context.Context
	cancel  context.CancelFunc
	stopped bool
}

func (a *Application) send(message string) error {
	log.Printf("Application: sending message... %s\n", message)

	if a.conn == nil {
		return fmt.Errorf("connection not set")
	}
	errorChan := make(chan error)
	cbCtx, err := a.conn.Write([]byte(message), cbio.NewWriterHandler(func(n int) {
		log.Printf("Application sent message: %d\n", n)
		errorChan <- nil
	}, func(err error) {
		log.Printf("Application sent message error: %v\n", err)
		errorChan <- err
	}))
	if err != nil {
		return err
	}
	select {
	case <-a.ctx.Done():
		return fmt.Errorf("application context done")
	case err := <-errorChan:
		return err
	case <-cbCtx.Done():
		log.Printf("Writing context done")
		return nil
	}
}

func (a *Application) Start(ctx context.Context) error {
	log.Println("Starting application...")
	a.ctx, a.cancel = context.WithCancel(ctx)
	a.stopped = false
	lastMessageTime := time.Now()
	go func() {
		for {
			log.Println("Application: message loop...")
			select {
			case <-a.ctx.Done():
				log.Println("Application context done...<<<<<<<<<<<<<<<<<<<<<<<<<<<<<")
				return
			case <-time.After(10 * time.Millisecond):
				startTime := time.Now()
				message := "Hello, world!, now is " + time.Now().Format(time.RFC3339)
				log.Printf("START:[%s] Sending message...: %s\n", startTime.Format(time.RFC3339), message)
				err := a.send(message)
				if err != nil {
					log.Println("Error sending message:", err)
				}
				log.Printf("END:[%f] Message sent: %s\n", time.Since(startTime).Seconds(), message)
				log.Printf("TIME SINCE LAST MESSAGE:[%f]\n", time.Since(lastMessageTime).Seconds())
				lastMessageTime = startTime
			}
		}
	}()

	return nil
}

func (a *Application) Shutdown() error {
	if a.stopped {
		log.Println("Application already stopped...")
		return nil
	}
	log.Println("Shutting down application...")
	if a.cancel != nil {
		log.Println("Application: Cancelling context...")
		a.cancel()
	}
	if a.conn != nil {
		log.Println("Application: Closing connection...")
		return a.conn.Close()
	}
	a.stopped = true
	log.Println("Application: Stopped...")
	return nil
}

func NewApplication() *Application {
	return &Application{}
}

func (a *Application) OnMessage(message []byte) {
	log.Println("Application received message:", string(message))
}

func (a *Application) OnError(err error) {
	log.Println("Application error:", err)
}

func (a *Application) OnOpen(conn cbio.WriteCloser) {
	log.Println("Application opened...")
	a.conn = conn
	a.Start(context.Background())
}

func (a *Application) OnClose(code int, reason string) {
	log.Println("Application closed:", code, reason)
	a.Shutdown()
}
