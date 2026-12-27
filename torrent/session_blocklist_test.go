package torrent

import (
	"bytes"
	"compress/gzip"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReloadBlocklist(t *testing.T) {
	const rules = "Bad people:1.2.3.0-1.2.3.255\n"
	var zipped bytes.Buffer
	w := gzip.NewWriter(&zipped)
	if _, err := w.Write([]byte(rules)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name        string
		contentType string
		body        []byte
	}{
		{"plain", "text/plain", []byte(rules)},
		{"x-gzip", "application/x-gzip", zipped.Bytes()},
		{"gzip", "application/gzip", zipped.Bytes()},
		{"octet-stream", "application/octet-stream", zipped.Bytes()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Type", tt.contentType)
				_, _ = w.Write(tt.body)
			}))
			defer srv.Close()

			s := newTestSession(t)
			s.config.BlocklistURL = srv.URL
			if err := s.reloadBlocklist(context.Background()); err != nil {
				t.Fatal(err)
			}
			if !s.blocklist.Blocked(net.IPv4(1, 2, 3, 4)) {
				t.Fatal("address is not blocked")
			}
		})
	}
}
