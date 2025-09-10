package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/zodimo/go-netkit"
)

var _ SockJsClient = (*client)(nil)

type ClientConfig struct {
	ConnectionFactory netkit.Connector
	// HeartbeatInterval defines the heartbeat frequency (default: 25 seconds)
	HeartbeatInterval time.Duration
}
type ClientConfigOption func(config *ClientConfig) error

func WithConnectionFactory(connectionFactory netkit.Connector) ClientConfigOption {
	return func(config *ClientConfig) error {
		config.ConnectionFactory = connectionFactory
		return nil
	}
}

func WithHeartbeatInterval(heartbeatInterval time.Duration) ClientConfigOption {
	return func(config *ClientConfig) error {
		config.HeartbeatInterval = heartbeatInterval
		return nil
	}
}

type client struct {
	config *ClientConfig
}

func (c *client) Connect(ctx context.Context) (netkit.TransportReceiver, error) {
	conn, err := c.config.ConnectionFactory.Connect(ctx)
	if err != nil {
		return nil, err
	}

	// Add SockJS protocol middleware
	sockjsMiddleware, err := NewSockJsProtocolMiddleware(c.config.HeartbeatInterval)
	if err != nil {
		return nil, err
	}

	return netkit.TransportReceiverFunc(func(handler netkit.TransportHandler) io.Closer {
		stack := netkit.NewStack()
		stack.Use(sockjsMiddleware)
		stack.Handler(handler)
		return conn.Receive(stack)
	}), nil
}

func NewClient(url string, options ...ClientConfigOption) SockJsClient {
	config := &ClientConfig{
		ConnectionFactory: NewWebsocketConnector(url, http.Header{}),
		HeartbeatInterval: 25 * time.Second,
	}
	for _, option := range options {
		option(config)
	}
	return &client{config: config}
}

func (c *client) Shutdown(ctx context.Context) error {
	return fmt.Errorf("not implemented")
}
