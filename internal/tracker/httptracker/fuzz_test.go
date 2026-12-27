package httptracker

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/cenkalti/rain/v2/internal/tracker"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func FuzzAnnounce(f *testing.F) {
	f.Add("d8:completei1e11:external ip4:\x01\x01\x01\x0110:incompletei2e8:intervali1800e12:min intervali60e5:peers6:\x01\x02\x03\x04\x1a\xe1e")
	f.Add("d8:intervali1800e5:peersld2:ip7:1.2.3.44:porti6881eed2:ip11:example.com4:porti1eeee")
	f.Add("d14:failure reason9:try later8:retry ini5ee")
	f.Add("d1:a" + strings.Repeat("l", 1<<20))
	f.Add("d5:peers2000000000:")
	u, err := url.Parse("http://tracker.test/announce")
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, body string) {
		trk := New(u.String(), u, time.Second, new(http.Transport), "test", 2<<20)
		trk.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode:    200,
				Header:        make(http.Header),
				ContentLength: int64(len(body)),
				Body:          io.NopCloser(strings.NewReader(body)),
				Request:       r,
			}, nil
		})
		resp, err := trk.Announce(context.Background(), tracker.AnnounceRequest{})
		if err != nil {
			return
		}
		for _, p := range resp.Peers {
			if p.IP == nil {
				t.Fatalf("peer without an IP: %v", p)
			}
		}
	})
}
