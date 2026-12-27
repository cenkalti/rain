package magnet

import (
	"encoding/hex"
	"reflect"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	u := "magnet:?xt=urn:btih:F60CC95E3566AF84C1AB223FD4CE80FA88E6438A&dn=sample_torrent&tr=udp%3a%2f%2ftracker.rain%3a2710"
	m, err := New(u)
	if err != nil {
		t.Fatal(err)
	}
	if hex.EncodeToString(m.InfoHash[:]) != strings.ToLower("F60CC95E3566AF84C1AB223FD4CE80FA88E6438A") {
		t.Fatal("invalid info hash")
	}
	if m.Name != "sample_torrent" {
		t.Fatal("invalid name")
	}
	if len(m.Trackers) != 1 {
		t.Fatal("invalid trackers")
	}
	if m.Trackers[0][0] != "udp://tracker.rain:2710" {
		t.Fatal("invalid tracker")
	}
	s := m.String()
	if !strings.EqualFold(u, s) {
		t.Log(u)
		t.Log(s)
		t.FailNow()
	}
}

func TestParseBase32(t *testing.T) {
	const want = "f60cc95e3566af84c1ab223fd4ce80fa88e6438a"
	for _, ih := range []string{
		"6YGMSXRVM2XYJQNLEI75JTUA7KEOMQ4K",
		"6ygmsxrvm2xyjqnlei75jtua7keomq4k",
	} {
		m, err := New("magnet:?xt=urn:btih:" + ih)
		if err != nil {
			t.Fatalf("%s: %v", ih, err)
		}
		if got := hex.EncodeToString(m.InfoHash[:]); got != want {
			t.Fatalf("%s: got info hash %s, want %s", ih, got, want)
		}
	}
}

func TestParseBase32Short(t *testing.T) {
	for name, ih := range map[string]string{
		"padding":  "6YGMSXRVM2XYJQNLEI75JTUA7K======",
		"newlines": strings.Repeat("%0A", 8) + "6YGMSXRVM2XYJQNLEI75JTUA",
	} {
		t.Run(name, func(t *testing.T) {
			m, err := New("magnet:?xt=urn:btih:" + ih)
			if err == nil {
				t.Fatalf("accepted as info hash %x", m.InfoHash)
			}
		})
	}
}

func TestParseHybrid(t *testing.T) {
	const (
		v1   = "xt=urn:btih:631a31dd0a46257d5078c0dee4e66e26f73e42ac"
		v2   = "xt=urn:btmh:1220d8dd32ac93357c368556af3ac1d95c9d76bd0dff6fa9833ecdac3d53134efabb"
		want = "631a31dd0a46257d5078c0dee4e66e26f73e42ac"
	)
	for _, u := range []string{
		"magnet:?" + v1 + "&" + v2,
		"magnet:?" + v2 + "&" + v1,
	} {
		m, err := New(u)
		if err != nil {
			t.Fatal(err)
		}
		if hex.EncodeToString(m.InfoHash[:]) != want {
			t.Fatalf("invalid info hash for %q", u)
		}
	}
}

func TestParseV2Only(t *testing.T) {
	u := "magnet:?xt=urn:btmh:1220d8dd32ac93357c368556af3ac1d95c9d76bd0dff6fa9833ecdac3d53134efabb"
	_, err := New(u)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestStringKeepsTierOrder(t *testing.T) {
	for _, trackers := range [][][]string{
		{{"http://a"}, {"http://b"}},
		{{"http://a", "http://b"}, {"http://c"}},
		{{"http://a"}, {"http://b", "http://c"}, {"http://d"}},
	} {
		m := Magnet{Trackers: trackers}
		got, err := New(m.String())
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got.Trackers, trackers) {
			t.Errorf("%s: got %v, want %v", m.String(), got.Trackers, trackers)
		}
	}
}
