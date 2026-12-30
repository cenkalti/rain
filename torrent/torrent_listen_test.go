package torrent

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// holdPort listens on the port, like another process on the host.
func holdPort(t *testing.T, port int) {
	t.Helper()
	l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.ParseIP("127.0.0.1"), Port: port})
	require.NoError(t, err)
	t.Cleanup(func() { _ = l.Close() })
}

func TestListenTriesAnotherPort(t *testing.T) {
	s := newTestSession(t)
	tor := addStoppedTorrent(t, s)
	heldPort := tor.Port()
	holdPort(t, heldPort)

	require.NoError(t, tor.Start())
	var port int
	select {
	case port = <-tor.torrent.NotifyListen():
	case <-time.After(timeout):
		t.Fatal("torrent is not listening")
	}

	assert.NotEqual(t, heldPort, port)
	assert.Equal(t, port, tor.Port())
	spec, err := s.resumer.Read(tor.ID())
	require.NoError(t, err)
	assert.Equal(t, port, spec.Port)

	s.mPorts.RLock()
	defer s.mPorts.RUnlock()
	assert.Contains(t, s.availablePorts, heldPort)
	assert.NotContains(t, s.availablePorts, port)
}

// The torrent keeps its port when no other port can be listened on.
func TestListenKeepsPortWhenAllPortsAreHeld(t *testing.T) {
	s := newTestSession(t)
	tor := addStoppedTorrent(t, s)
	heldPort := tor.Port()
	otherPort, err := s.getPort()
	require.NoError(t, err)
	holdPort(t, heldPort)
	holdPort(t, otherPort)
	s.mPorts.Lock()
	s.availablePorts = map[int]struct{}{otherPort: {}}
	s.mPorts.Unlock()

	listener := query(tor.torrent, tor.torrent.listen)

	assert.Nil(t, listener)
	assert.Equal(t, heldPort, tor.Port())
	s.mPorts.RLock()
	defer s.mPorts.RUnlock()
	assert.Equal(t, map[int]struct{}{otherPort: {}}, s.availablePorts)
}
