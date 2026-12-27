// Package tracker provides support for announcing torrents to HTTP and UDP trackers.
package tracker

import (
	"context"
	"errors"
	"net"
	"strconv"
	"time"

	"github.com/cenkalti/rain/v2/internal/safebencode"
	"github.com/zeebo/bencode"
)

// Tracker tracks the IP address of peers of a Torrent swarm.
type Tracker interface {
	// Announce transfer to the tracker.
	// Announce should be called periodically with the interval returned in AnnounceResponse.
	// Announce should also be called on specific events.
	Announce(ctx context.Context, req AnnounceRequest) (*AnnounceResponse, error)

	// URL of the tracker.
	URL() string
}

// AnnounceRequest contains the parameters that are sent in an announce request to trackers.
type AnnounceRequest struct {
	Torrent Torrent
	Event   Event
	NumWant int
}

// AnnounceResponse contains fields from a response to announce request.
type AnnounceResponse struct {
	Interval       time.Duration
	MinInterval    time.Duration
	Leechers       int32
	Seeders        int32
	WarningMessage string
	Peers          []*net.TCPAddr
}

// ErrDecode is returned from Tracker.Announce method when there is problem with the encoding of response.
var ErrDecode = errors.New("cannot decode response")

// Error is the string that is sent by the tracker from announce or scrape.
type Error struct {
	FailureReason string
	RetryIn       time.Duration
}

func (e *Error) Error() string { return e.FailureReason }

// maxRetryIn limits how long a tracker can delay the next announce.
const maxRetryIn = 24 * time.Hour

// ParseRetryIn returns the value of the "retry in" key of a failure response, at most 24 hours.
// It is either a positive integer, the number of minutes to wait, or the string "never".
// A number sent as a string is accepted too. Returns zero if there is no usable number.
// https://www.bittorrent.org/beps/bep_0031.html
func ParseRetryIn(b bencode.RawMessage) time.Duration {
	var minutes int64
	if safebencode.DecodeBytes(b, &minutes) != nil {
		var s string
		if safebencode.DecodeBytes(b, &s) != nil {
			return 0
		}
		var err error
		minutes, err = strconv.ParseInt(s, 10, 64)
		if err != nil {
			return 0
		}
	}
	// Limit before converting to time.Duration because large values overflow.
	return time.Duration(min(max(minutes, 0), int64(maxRetryIn/time.Minute))) * time.Minute
}
