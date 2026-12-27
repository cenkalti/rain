package httptracker_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/cenkalti/rain/v2/internal/tracker"
	"github.com/cenkalti/rain/v2/internal/tracker/httptracker"
	"github.com/cenkalti/rain/v2/internal/trackertest"
)

const timeout = 2 * time.Second

func startHTTPTracker(t *testing.T) (stop func()) {
	trk, err := trackertest.NewHTTP("127.0.0.1:5000")
	if err != nil {
		t.Fatal(err)
	}
	return func() {
		if err := trk.Close(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestHTTPTracker(t *testing.T) {
	defer startHTTPTracker(t)()

	const rawURL = "http://127.0.0.1:5000/announce"
	u, err := url.Parse(rawURL)
	if err != nil {
		t.Fatal(err)
	}

	trk := httptracker.New(rawURL, u, timeout, new(http.Transport), "Mozilla/5.0", 2*1024*1024)

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// Seeder
	req := tracker.AnnounceRequest{
		Torrent: tracker.Torrent{
			InfoHash:  [20]byte{6},
			PeerID:    [20]byte{1},
			Port:      1111,
			BytesLeft: 0,
		},
	}
	_, err = trk.Announce(ctx, req)
	if err != nil {
		t.Fatal(err)
	}

	// Leecher
	req = tracker.AnnounceRequest{
		Torrent: tracker.Torrent{
			InfoHash:  [20]byte{6},
			PeerID:    [20]byte{2},
			Port:      2222,
			BytesLeft: 1,
		},
		NumWant: 10,
	}
	resp, err := trk.Announce(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Peers) != 1 {
		t.Logf("%#v", resp)
		t.FailNow()
	}
	addr := resp.Peers[0]
	if addr.Port != 1111 {
		t.Log(addr.String())
		t.FailNow()
	}
}

func TestHTTPTrackerRetryIn(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("d14:failure reason9:try later8:retry ini5ee"))
	}))
	defer srv.Close()
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	trk := httptracker.New(srv.URL, u, timeout, new(http.Transport), "Mozilla/5.0", 2*1024*1024)
	_, err = trk.Announce(context.Background(), tracker.AnnounceRequest{})
	var terr *tracker.Error
	if !errors.As(err, &terr) {
		t.Fatalf("got error %v, want a tracker error", err)
	}
	if terr.FailureReason != "try later" || terr.RetryIn != 5*time.Minute {
		t.Fatalf("got %+v", terr)
	}
}

func TestHTTPTrackerID(t *testing.T) {
	const id = "a b&left=0#\x01\xff"
	var got []url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.URL.Query())
		_, _ = fmt.Fprintf(w, "d8:intervali60e10:tracker id%d:%se", len(id), id)
	}))
	defer srv.Close()
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}

	trk := httptracker.New(srv.URL, u, timeout, new(http.Transport), "Mozilla/5.0", 2*1024*1024)
	req := tracker.AnnounceRequest{Torrent: tracker.Torrent{BytesLeft: 1}}
	for range 2 {
		if _, err = trk.Announce(context.Background(), req); err != nil {
			t.Fatal(err)
		}
	}
	if got[0].Has("trackerid") {
		t.Fatalf("first announce has tracker id %q", got[0].Get("trackerid"))
	}
	if v := got[1]["trackerid"]; len(v) != 1 || v[0] != id {
		t.Fatalf("got tracker id %q, want %q", v, id)
	}
	if v := got[1]["left"]; len(v) != 1 || v[0] != "1" {
		t.Fatalf("got left %q", v)
	}
}
