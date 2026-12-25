package tracker

import (
	"context"
	"errors"
	"math/rand/v2"
	"sync"
	"time"
)

// Tier implements the Tracker interface and contains multiple Trackers which tries to announce to the working Tracker.
type Tier struct {
	Trackers []Tracker

	m     sync.Mutex
	index int
	// Trackers that asked for a wait with Error.RetryIn, by index.
	retryAt map[int]time.Time
}

var _ Tracker = (*Tier)(nil)

// NewTier returns a new Tier.
func NewTier(trackers []Tracker) *Tier {
	rand.Shuffle(len(trackers), func(i, j int) { trackers[i], trackers[j] = trackers[j], trackers[i] })
	return &Tier{
		Trackers: trackers,
	}
}

// Announce a torrent to the tracker.
// If announce fails, the next announce will be made to the next Tracker in the tier that did not ask for a wait.
// Error.RetryIn is set in the returned error only if all Trackers in the tier have asked for a wait.
func (t *Tier) Announce(ctx context.Context, req AnnounceRequest) (*AnnounceResponse, error) {
	index := t.loadIndex()
	resp, err := t.Trackers[index].Announce(ctx, req)

	t.m.Lock()
	defer t.m.Unlock()
	delete(t.retryAt, index)
	if err == nil {
		return resp, nil
	}
	var terr *Error
	isTrackerError := errors.As(err, &terr)
	if isTrackerError && terr.RetryIn > 0 {
		if t.retryAt == nil {
			t.retryAt = make(map[int]time.Time)
		}
		t.retryAt[index] = time.Now().Add(terr.RetryIn)
	}
	next, wait := t.next(index)
	// Announces may run concurrently. Another one may have moved the index already.
	if t.index == index {
		t.index = next
	}
	if isTrackerError {
		err = &Error{FailureReason: terr.FailureReason, RetryIn: wait}
	}
	return nil, err
}

// next returns the first Tracker after index that can be announced now.
// If all of them are waiting, it returns the one that is available first and the time left for it.
func (t *Tier) next(index int) (next int, wait time.Duration) {
	for i := range t.Trackers {
		candidate := (index + 1 + i) % len(t.Trackers)
		left := max(time.Until(t.retryAt[candidate]), 0)
		if left == 0 {
			return candidate, 0
		}
		if i == 0 || left < wait {
			next, wait = candidate, left
		}
	}
	return next, wait
}

// URL returns the current Tracker in the Tier.
func (t *Tier) URL() string {
	return t.Trackers[t.loadIndex()].URL()
}

func (t *Tier) loadIndex() int {
	t.m.Lock()
	defer t.m.Unlock()
	return t.index
}
