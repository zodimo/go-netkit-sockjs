package client

import (
	"context"

	"github.com/zodimo/go-netkit"
)

type SockJsClient interface {
	Connect(ctx context.Context) (netkit.TransportReceiver, error)
	Shutdown(ctx context.Context) error
}
