package torrent

import (
	"net"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zeebo/bencode"
)

// The DHT port is open to anyone, a single packet must not exhaust the memory or stop the node.
func TestDHTHostilePackets(t *testing.T) {
	cfg := newTestConfig(t)
	cfg.DHTEnabled = true
	cfg.DHTHost = "127.0.0.1"
	cfg.DHTPort = 0
	cfg.DHTBootstrapNodes = nil
	s, err := NewSession(cfg)
	require.NoError(t, err)
	defer s.Close()

	conn, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: s.dht.Port()})
	require.NoError(t, err)
	defer conn.Close()

	id := strings.Repeat("a", 20)
	// Replies are matched by transaction ID because the node sends its own queries too.
	query := func(tid, q string, args map[string]any) map[string]any {
		t.Helper()
		args["id"] = id
		b, err := bencode.EncodeBytes(map[string]any{"t": tid, "y": "q", "q": q, "a": args})
		require.NoError(t, err)
		_, err = conn.Write(b)
		require.NoError(t, err)
		require.NoError(t, conn.SetReadDeadline(time.Now().Add(5*time.Second)))
		buf := make([]byte, 4096)
		for {
			n, err := conn.Read(buf)
			require.NoError(t, err, "no reply to %s", q)
			var m map[string]any
			require.NoError(t, bencode.DecodeBytes(buf[:n], &m))
			if m["t"] == tid {
				require.Equal(t, "r", m["y"])
				return m["r"].(map[string]any)
			}
		}
	}

	assert.Len(t, query("t1", "ping", map[string]any{})["id"], 20)

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for _, p := range []string{
		"d1:t2000000000:",
		"d1:x2000000000:",
		"d1:a" + strings.Repeat("l", 1400),
	} {
		_, err = conn.Write([]byte(p))
		require.NoError(t, err)
	}
	assert.Len(t, query("t2", "ping", map[string]any{})["id"], 20, "node must still work")
	runtime.ReadMemStats(&after)
	assert.Less(t, after.TotalAlloc-before.TotalAlloc, uint64(100<<20))

	r := query("t3", "get_peers", map[string]any{"info_hash": strings.Repeat("b", 20)})
	assert.NotEmpty(t, r["token"])
}
