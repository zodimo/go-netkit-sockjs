package client

import (
	"io"
	"math/rand"
	"strconv"
	"strings"
)

type BaseTransportConfig struct {
	URL string
}

type TransportType string

const (
	TransportTypeWebSocket TransportType = "websocket"
	TransportTypeXHR       TransportType = "xhr"
)

// TransportFactory creates a transport connection
type TransportFactory func() (io.ReadWriteCloser, error)

// TransportFactories maps transport types to their factory functions
type TransportFactories map[TransportType]TransportFactory

func paddedRandomIntn(max int) string {
	var (
		ml = len(strconv.Itoa(max))
		ri = rand.Intn(max)
		is = strconv.Itoa(ri)
	)

	if len(is) < ml {
		is = strings.Repeat("0", ml-len(is)) + is
	}

	return is
}
