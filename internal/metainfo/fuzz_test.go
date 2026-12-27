package metainfo

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/zeebo/bencode"
)

func FuzzNewInfo(f *testing.F) {
	add := func(info map[string]any) {
		info["piece length"] = 16384
		info["pieces"] = strings.Repeat("x", 20)
		b, err := bencode.EncodeBytes(info)
		require.NoError(f, err)
		f.Add(b, true, true)
	}
	add(map[string]any{"name": "single", "length": 100})
	add(map[string]any{"name": "multi", "private": 1, "files": []any{
		map[string]any{"length": 60, "path": []string{"dir", "a"}, "path.utf-8": []string{"dir", "b"}},
		map[string]any{"length": 40, "path": []string{".pad", "40"}, "attr": "p"},
	}})
	add(map[string]any{"name": "negative", "files": []any{
		map[string]any{"length": 200, "path": []string{"a"}},
		map[string]any{"length": -100, "path": []string{"b"}, "attr": "p"},
	}})
	f.Fuzz(func(t *testing.T, b []byte, utf8, pad bool) {
		info, err := NewInfo(b, utf8, pad)
		if err != nil {
			return
		}
		checkInfo(t, info)
	})
}

func checkInfo(t *testing.T, info *Info) {
	t.Helper()
	var total int64
	for _, file := range info.Files {
		if file.Length < 0 {
			t.Fatalf("negative file length: %+v", file)
		}
		if !filepath.IsLocal(file.Path) {
			t.Fatalf("path is outside of the root: %q", file.Path)
		}
		total += file.Length
	}
	if total != info.Length {
		t.Fatalf("sum of file lengths is %d, torrent length is %d", total, info.Length)
	}
	if info.Length <= 0 || info.Length > int64(info.PieceLength)*int64(info.NumPieces) {
		t.Fatalf("invalid length %d for %d pieces of %d bytes", info.Length, info.NumPieces, info.PieceLength)
	}
	for i := range info.NumPieces {
		if len(info.PieceHash(i)) != 20 {
			t.Fatalf("invalid hash for piece %d", i)
		}
	}
}

func FuzzNew(f *testing.F) {
	f.Add([]byte("d8:announce10:http://a/b13:announce-listll10:http://c/dee4:infod6:lengthi1e4:name1:a12:piece lengthi16384e6:pieces20:xxxxxxxxxxxxxxxxxxxxe8:url-list10:http://e/fe"))
	f.Add([]byte("d4:infod6:lengthi1e12:piece lengthi16384e6:pieces20:xxxxxxxxxxxxxxxxxxxxe8:url-listl10:http://e/fee"))
	f.Fuzz(func(t *testing.T, b []byte) {
		mi, err := New(bytes.NewReader(b))
		if err != nil {
			return
		}
		checkInfo(t, &mi.Info)
		for _, tier := range mi.AnnounceList {
			if len(tier) == 0 {
				t.Fatal("empty tier")
			}
		}
	})
}
