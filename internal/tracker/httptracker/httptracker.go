package httptracker

import (
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/cenkalti/rain/v2/internal/logger"
	"github.com/cenkalti/rain/v2/internal/safebencode"
	"github.com/cenkalti/rain/v2/internal/tracker"
	"github.com/zeebo/bencode"
)

// HTTPTracker is a torrent tracker that talks HTTP.
type HTTPTracker struct {
	rawURL            string
	log               logger.Logger
	http              *http.Client
	transport         *http.Transport
	trackerID         string
	userAgent         string
	maxResponseLength int64
}

var _ tracker.Tracker = (*HTTPTracker)(nil)

// New returns a new HTTPTracker.
func New(rawURL string, u *url.URL, timeout time.Duration, t *http.Transport, userAgent string, maxResponseLength int64) *HTTPTracker {
	return &HTTPTracker{
		rawURL:            rawURL,
		log:               logger.New("tracker " + u.Host),
		transport:         t,
		userAgent:         userAgent,
		maxResponseLength: maxResponseLength,
		http: &http.Client{
			Timeout:   timeout,
			Transport: t,
		},
	}
}

// URL returns the URL string of the tracker.
func (t *HTTPTracker) URL() string {
	return t.rawURL
}

// Announce the torrent by doing a GET request to the tracker.
func (t *HTTPTracker) Announce(ctx context.Context, req tracker.AnnounceRequest) (*tracker.AnnounceResponse, error) {
	// Some private trackers require that first two parameters be info_hash and peer_id.
	// This is the reason we don't use url.Values to encode query params.
	var sb strings.Builder
	sb.WriteString(t.rawURL)
	if strings.ContainsRune(t.rawURL, '?') {
		sb.WriteString("&info_hash=")
	} else {
		sb.WriteString("?info_hash=")
	}
	sb.WriteString(percentEscape(req.Torrent.InfoHash))
	sb.WriteString("&peer_id=")
	sb.WriteString(peerIDEscape(req.Torrent.PeerID))
	sb.WriteString("&port=")
	sb.WriteString(strconv.Itoa(req.Torrent.Port))
	sb.WriteString("&uploaded=")
	sb.WriteString(strconv.FormatInt(req.Torrent.BytesUploaded, 10))
	sb.WriteString("&downloaded=")
	sb.WriteString(strconv.FormatInt(req.Torrent.BytesDownloaded, 10))
	sb.WriteString("&left=")
	sb.WriteString(strconv.FormatInt(req.Torrent.BytesLeft, 10))
	sb.WriteString("&compact=1")
	sb.WriteString("&no_peer_id=1")
	sb.WriteString("&numwant=")
	sb.WriteString(strconv.Itoa(req.NumWant))

	if req.Event != tracker.EventNone {
		sb.WriteString("&event=")
		sb.WriteString(req.Event.String())
	}
	if t.trackerID != "" {
		sb.WriteString("&trackerid=")
		sb.WriteString(url.QueryEscape(t.trackerID))
	}
	sb.WriteString("&key=")
	sb.WriteString(hex.EncodeToString(req.Torrent.PeerID[16:20]))

	t.log.Debugf("making request to: %q", sb.String())

	httpReq, err := http.NewRequest(http.MethodGet, sb.String(), nil)
	if err != nil {
		return nil, err
	}
	httpReq = httpReq.WithContext(ctx)

	httpReq.Header.Set("User-Agent", t.userAgent)

	doReq := func() (int, http.Header, []byte, error) {
		resp, err := t.http.Do(httpReq)
		if err != nil {
			return 0, nil, nil, err
		}
		t.log.Debugf("tracker responded %d with %d bytes body", resp.StatusCode, resp.ContentLength)
		defer resp.Body.Close()
		if resp.ContentLength > t.maxResponseLength {
			return 0, resp.Header, nil, fmt.Errorf("tracker respsonse too large: %d", resp.ContentLength)
		}
		r := io.LimitReader(resp.Body, t.maxResponseLength)
		data, err := io.ReadAll(r)
		return resp.StatusCode, resp.Header, data, err
	}

	code, header, body, err := doReq()
	if uerr, ok := err.(*url.Error); ok && uerr.Err == context.Canceled {
		return nil, context.Canceled
	}
	if err != nil {
		return nil, err
	}
	t.log.Debugf("read %d bytes from body", len(body))

	var response announceResponse
	err = safebencode.DecodeBytes(body, &response)
	if err != nil {
		if code != 200 {
			return nil, &StatusError{
				Code:   code,
				Header: header,
				Body:   string(body),
			}
		}
		return nil, tracker.ErrDecode
	}

	if response.FailureReason != "" {
		return nil, &tracker.Error{
			FailureReason: response.FailureReason,
			RetryIn:       tracker.ParseRetryIn(response.RetryIn),
		}
	}

	if response.TrackerID != "" {
		t.trackerID = response.TrackerID
	}

	// Peers may be in binary or dictionary model.
	var peers []*net.TCPAddr
	if len(response.Peers) > 0 {
		if response.Peers[0] == 'l' {
			peers, err = parsePeersDictionary(response.Peers)
		} else {
			var b []byte
			err = safebencode.DecodeBytes(response.Peers, &b)
			if err != nil {
				return nil, tracker.ErrDecode
			}
			peers, err = tracker.DecodePeersCompact(b)
		}
	}
	if err != nil {
		return nil, err
	}
	t.log.Debugf("got %d peers", len(peers))

	// Remove our own address from the peer list.
	peers = filterExternalIP(peers, response.ExternalIP)

	return &tracker.AnnounceResponse{
		Interval:       time.Duration(response.Interval) * time.Second,
		MinInterval:    time.Duration(response.MinInterval) * time.Second,
		Leechers:       response.Incomplete,
		Seeders:        response.Complete,
		Peers:          peers,
		WarningMessage: response.WarningMessage,
	}, nil
}

// filterExternalIP returns peers with any entry matching the client's own
// external IP (as reported by the tracker) removed, so the client does not try
// to connect to itself. It filters in place, preserving order.
func filterExternalIP(peers []*net.TCPAddr, externalIP []byte) []*net.TCPAddr {
	if len(externalIP) == 0 {
		return peers
	}
	kept := peers[:0]
	for _, p := range peers {
		if !p.IP.Equal(externalIP) {
			kept = append(kept, p)
		}
	}
	return kept
}

// percentEscape puts `%` before every byte. It is used for info_hash only.
// Some trackers don't like the output of url.QueryEscape function because it may skip encoding safe characters.
// This function escapes every byte explicitly. peer_id is encoded with peerIDEscape instead, because some private
// trackers require its unreserved characters to be sent as is.
func percentEscape(b [20]byte) string {
	var sb strings.Builder
	sb.Grow(60)
	s := hex.EncodeToString(b[:])
	for i := range 20 {
		sb.WriteRune('%')
		sb.WriteByte(s[i*2])
		sb.WriteByte(s[i*2+1])
	}
	return sb.String()
}

// peerIDEscape percent-encodes the peer id but writes the unreserved characters of RFC 3986 as is, like common
// clients do. Some private trackers identify the client from the literal peer id prefix in the query string and
// reject the announce when the prefix is encoded.
func peerIDEscape(b [20]byte) string {
	const hexDigits = "0123456789abcdef"
	var sb strings.Builder
	sb.Grow(60)
	for _, c := range b {
		if isUnreserved(c) {
			sb.WriteByte(c)
			continue
		}
		sb.WriteByte('%')
		sb.WriteByte(hexDigits[c>>4])
		sb.WriteByte(hexDigits[c&0x0f])
	}
	return sb.String()
}

func isUnreserved(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '-' || c == '.' || c == '_' || c == '~'
}

func parsePeersDictionary(b bencode.RawMessage) ([]*net.TCPAddr, error) {
	var peers []struct {
		IP   string `bencode:"ip"`
		Port uint16 `bencode:"port"`
	}
	err := safebencode.DecodeBytes(b, &peers)
	if err != nil {
		return nil, tracker.ErrDecode
	}

	addrs := make([]*net.TCPAddr, 0, len(peers))
	for _, p := range peers {
		// BEP 3 allows a DNS name here. It is not resolved, and dialing an address
		// without an IP would connect to the local host.
		ip := net.ParseIP(p.IP)
		if ip == nil {
			continue
		}
		addrs = append(addrs, &net.TCPAddr{IP: ip, Port: int(p.Port)})
	}
	return addrs, nil
}
