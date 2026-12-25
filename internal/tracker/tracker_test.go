package tracker

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zeebo/bencode"
)

func TestEventString(t *testing.T) {
	cases := map[Event]string{
		EventNone:      "empty",
		EventCompleted: "completed",
		EventStarted:   "started",
		EventStopped:   "stopped",
	}
	for e, want := range cases {
		assert.Equal(t, want, e.String())
	}
}

func TestErrorMessage(t *testing.T) {
	err := &Error{FailureReason: "torrent not allowed", RetryIn: time.Minute}
	assert.EqualError(t, err, "torrent not allowed")
}

func TestParseRetryIn(t *testing.T) {
	cases := map[string]time.Duration{
		"i5e":     5 * time.Minute,
		"1:5":     5 * time.Minute,
		"5:never": 0,
		"i1440e":  24 * time.Hour,
		"i1441e":  24 * time.Hour,
		"4:1441":  24 * time.Hour,
		// Overflows time.Duration when converted to minutes.
		"i200000000e": 24 * time.Hour,
		// Overflows int32.
		"i4294967301e": 24 * time.Hour,
		"i-5e":         0,
		"le":           0,
		"":             0,
	}
	for in, want := range cases {
		assert.Equal(t, want, ParseRetryIn(bencode.RawMessage(in)), in)
	}
}

// fakeTracker is a Tracker stub that records how many times it was announced to
// and returns a preconfigured response/error.
type fakeTracker struct {
	url  string
	resp *AnnounceResponse
	err  error
	hits int
}

func (f *fakeTracker) Announce(_ context.Context, _ AnnounceRequest) (*AnnounceResponse, error) {
	f.hits++
	return f.resp, f.err
}

func (f *fakeTracker) URL() string { return f.url }

func TestNewTierKeepsAllTrackers(t *testing.T) {
	trackers := []Tracker{
		&fakeTracker{url: "a"},
		&fakeTracker{url: "b"},
		&fakeTracker{url: "c"},
	}
	tier := NewTier(trackers)
	require.Len(t, tier.Trackers, 3)

	// NewTier shuffles, so assert the set is preserved rather than the order.
	got := map[string]bool{}
	for _, tr := range tier.Trackers {
		got[tr.URL()] = true
	}
	assert.Equal(t, map[string]bool{"a": true, "b": true, "c": true}, got)
}

func TestTierAnnounceAdvancesOnError(t *testing.T) {
	resp := &AnnounceResponse{}
	t0 := &fakeTracker{url: "t0", err: errors.New("boom")}
	t1 := &fakeTracker{url: "t1", resp: resp}
	tier := &Tier{Trackers: []Tracker{t0, t1}}

	// First announce hits t0 which fails; the tier advances to t1.
	_, err := tier.Announce(context.Background(), AnnounceRequest{})
	require.Error(t, err)
	assert.Equal(t, 1, t0.hits)
	assert.Equal(t, "t1", tier.URL())

	// Second announce now goes to t1 and succeeds.
	got, err := tier.Announce(context.Background(), AnnounceRequest{})
	require.NoError(t, err)
	assert.Same(t, resp, got)
	assert.Equal(t, 1, t1.hits)
}

func TestTierAnnounceKeepsIndexOnSuccess(t *testing.T) {
	t0 := &fakeTracker{url: "t0", resp: &AnnounceResponse{}}
	t1 := &fakeTracker{url: "t1"}
	tier := &Tier{Trackers: []Tracker{t0, t1}}

	for range 3 {
		_, err := tier.Announce(context.Background(), AnnounceRequest{})
		require.NoError(t, err)
	}
	assert.Equal(t, 3, t0.hits)
	assert.Equal(t, 0, t1.hits)
	assert.Equal(t, "t0", tier.URL())
}

func TestTierAnnounceKeepsRotating(t *testing.T) {
	t0 := &fakeTracker{url: "t0", err: errors.New("boom")}
	t1 := &fakeTracker{url: "t1", err: errors.New("boom")}
	tier := &Tier{Trackers: []Tracker{t0, t1}}

	for range 6 {
		_, err := tier.Announce(context.Background(), AnnounceRequest{})
		require.Error(t, err)
	}
	assert.Equal(t, 3, t0.hits)
	assert.Equal(t, 3, t1.hits)
}

func announceRetryIn(t *testing.T, tier *Tier) time.Duration {
	t.Helper()
	_, err := tier.Announce(context.Background(), AnnounceRequest{})
	var terr *Error
	require.ErrorAs(t, err, &terr)
	assert.Equal(t, "busy", terr.FailureReason)
	return terr.RetryIn
}

func TestTierRetryInSingleTracker(t *testing.T) {
	tier := &Tier{Trackers: []Tracker{
		&fakeTracker{url: "t0", err: &Error{FailureReason: "busy", RetryIn: time.Hour}},
	}}
	synctest.Test(t, func(t *testing.T) {
		assert.Equal(t, time.Hour, announceRetryIn(t, tier))
	})
}

func TestTierRetryInDoesNotDelayOthers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		t0 := &fakeTracker{url: "t0", err: &Error{FailureReason: "busy", RetryIn: time.Hour}}
		t1 := &fakeTracker{url: "t1", err: errors.New("boom")}
		tier := &Tier{Trackers: []Tracker{t0, t1}}

		assert.Zero(t, announceRetryIn(t, tier), "t1 can be tried without waiting for t0")

		// t0 is skipped until its wait is over.
		for range 3 {
			assert.Equal(t, "t1", tier.URL())
			_, err := tier.Announce(context.Background(), AnnounceRequest{})
			require.EqualError(t, err, "boom")
		}
		assert.Equal(t, 1, t0.hits)

		time.Sleep(time.Hour)
		_, err := tier.Announce(context.Background(), AnnounceRequest{})
		require.EqualError(t, err, "boom")
		assert.Equal(t, "t0", tier.URL())
	})
}

func TestTierRetryInAllWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		tier := &Tier{Trackers: []Tracker{
			&fakeTracker{url: "t0", err: &Error{FailureReason: "busy", RetryIn: 10 * time.Minute}},
			&fakeTracker{url: "t1", err: &Error{FailureReason: "busy", RetryIn: time.Hour}},
		}}

		assert.Zero(t, announceRetryIn(t, tier))
		time.Sleep(time.Minute)
		assert.Equal(t, 9*time.Minute, announceRetryIn(t, tier), "wait for the tracker that is available first")
		assert.Equal(t, "t0", tier.URL())
	})
}
