package httptracker

import "testing"

func TestPeerIDEscape(t *testing.T) {
	id := func(s string) (b [20]byte) {
		if len(s) != 20 {
			t.Fatalf("peer id %q has length %d", s, len(s))
		}
		copy(b[:], s)
		return
	}
	cases := []struct {
		name string
		in   [20]byte
		want string
	}{
		{
			name: "prefix with binary suffix",
			in:   id("-RN2.5.1-\x00\x01\x02\x03\x04\x05\x06\x07\x08\x09\x0a"),
			want: "-RN2.5.1-%00%01%02%03%04%05%06%07%08%09%0a",
		},
		{
			name: "all unreserved",
			in:   id("abc-._~XYZ0123456789"),
			want: "abc-._~XYZ0123456789",
		},
		{
			name: "range boundaries and reserved",
			in:   id("/:@[`{\x7f\x80\xff +%&09azAZ~"),
			want: "%2f%3a%40%5b%60%7b%7f%80%ff%20%2b%25%2609azAZ~",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := peerIDEscape(c.in); got != c.want {
				t.Errorf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestPercentEscapeEncodesEveryByte(t *testing.T) {
	var b [20]byte
	copy(b[:], "-RN2.5.1-abcdefghijk")
	want := "%2d%52%4e%32%2e%35%2e%31%2d%61%62%63%64%65%66%67%68%69%6a%6b"
	if got := percentEscape(b); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
