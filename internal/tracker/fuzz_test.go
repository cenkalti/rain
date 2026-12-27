package tracker

import (
	"testing"
)

func FuzzParseRetryIn(f *testing.F) {
	f.Add([]byte("i5e"))
	f.Add([]byte("1:5"))
	f.Add([]byte("5:never"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if d := ParseRetryIn(b); d < 0 || d > maxRetryIn {
			t.Fatalf("out of range: %s", d)
		}
	})
}
