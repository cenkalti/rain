package torrent

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	cp "github.com/otiai10/copy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Stopping a torrent releases its pieces, but the bytes completed must still be
// reported from the bitfield, both in Stats and in the "stopped" announce.
func TestStoppedTorrentReportsBytesCompleted(t *testing.T) {
	announces, srv := newTestTracker(t)
	s := newTestSession(t)

	f, err := os.Open(torrentFile)
	require.NoError(t, err)
	defer f.Close()
	tor, err := s.AddTorrent(f, &AddTorrentOptions{Stopped: true})
	require.NoError(t, err)

	dir := filepath.Join(s.config.DataDir, tor.ID())
	require.NoError(t, os.Mkdir(dir, os.ModeDir|s.config.FilePermissions))
	require.NoError(t, cp.Copy(filepath.Join(torrentDataDir, torrentName), filepath.Join(dir, torrentName)))

	tor.torrent.trackers = nil
	require.NoError(t, tor.AddTracker(srv.URL+"/announce"))
	require.NoError(t, tor.Start())

	select {
	case <-tor.NotifyComplete():
	case <-time.After(timeout):
		t.Fatal("torrent did not complete")
	}

	// The "stopped" event is sent only to trackers that have responded before.
	require.Eventually(t, func() bool {
		trackers := tor.Trackers()
		return len(trackers) == 1 && trackers[0].Status == Working
	}, timeout, time.Millisecond)

	require.NoError(t, tor.Stop())

	for {
		q := recvAnnounce(t, announces)
		if q.Get("event") == "stopped" {
			assert.Equal(t, "0", q.Get("left"))
			break
		}
	}

	stats := tor.Stats()
	assert.Equal(t, stats.Bytes.Total, stats.Bytes.Completed)
	assert.Zero(t, stats.Bytes.Incomplete)
}
