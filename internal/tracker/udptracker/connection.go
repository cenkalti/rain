package udptracker

import (
	"context"
	"net"
	"time"
)

type connection struct {
	*requestBase
	*connectRequest

	// Releases the context of the connection attempt.
	cancel context.CancelFunc

	// holds the announce requests that needs to be sent after the connection is successful.
	requests []*transportRequest

	// These fields are set by Transport.Run loop if connected successfully.
	addr        *net.UDPAddr
	id          int64
	connectedAt time.Time
}

var _ udpRequest = (*connection)(nil)

func newConnection(req *transportRequest) *connection {
	// Other requests may wait for the same connection, so it must not end with the first one.
	ctx, cancel := context.WithTimeout(context.Background(), announceTimeout)
	return &connection{
		requestBase:    newRequestBase(ctx, req.dest),
		connectRequest: newConnectRequest(),
		cancel:         cancel,
		requests:       []*transportRequest{req},
	}
}
