package safebencode

import (
	"bytes"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zeebo/bencode"
)

func TestDecodePrefix(t *testing.T) {
	var v struct {
		A int      `bencode:"a"`
		B []string `bencode:"b"`
	}
	const value = "d1:ai5e1:bl1:x2:yzee"
	n, err := DecodePrefix([]byte(value+"trailing"), &v)
	require.NoError(t, err)
	assert.Equal(t, len(value), n)
	assert.Equal(t, 5, v.A)
	assert.Equal(t, []string{"x", "yz"}, v.B)
}

func TestDecodeInvalid(t *testing.T) {
	for _, s := range []string{"", "x", "i5", "5", "5:abcd", "-1:", "l", "li5e", "d", "d1:a", "d1:ae", "di5ei5ee", "99999999999:"} {
		var v any
		assert.Error(t, DecodeBytes([]byte(s), &v), "%q", s)
	}
}

func TestDecodeDepth(t *testing.T) {
	nested := func(n int) []byte { return []byte(strings.Repeat("l", n) + strings.Repeat("e", n)) }
	var v any
	require.NoError(t, DecodeBytes(nested(maxDepth), &v))
	require.ErrorIs(t, DecodeBytes(nested(maxDepth+1), &v), errTooDeep)
	require.ErrorIs(t, DecodeBytes(bytes.Repeat([]byte("l"), 5<<20), &v), errTooDeep)
	require.ErrorIs(t, DecodeBytes(bytes.Repeat([]byte("d1:a"), 5<<20), &v), errTooDeep)
}

func TestDecodeDoesNotAllocateDeclaredLength(t *testing.T) {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	var v any
	require.ErrorIs(t, DecodeBytes([]byte("2000000000:"), &v), errTooLong)
	require.ErrorIs(t, DecodeBytes([]byte("d2000000000:"), &v), errTooLong)
	runtime.ReadMemStats(&after)
	assert.Less(t, after.TotalAlloc-before.TotalAlloc, uint64(1<<20))
}

// The check must accept everything that the library can decode, except the values it is meant to reject.
func FuzzValueLen(f *testing.F) {
	f.Add([]byte("d1:ai5e1:bl1:x2:yzeetrailing"))
	f.Add([]byte("li-1e0:dee"))
	f.Fuzz(func(t *testing.T, b []byte) {
		n, checkErr := valueLen(b)
		if checkErr == errTooDeep || checkErr == errTooLong {
			return
		}
		var v any
		dec := bencode.NewDecoder(bytes.NewReader(b))
		err := dec.Decode(&v)
		if err != nil {
			return
		}
		if checkErr != nil {
			t.Fatalf("library decodes %q but check fails: %v", b, checkErr)
		}
		if n != dec.BytesParsed() {
			t.Fatalf("length of %q is %d, library parsed %d", b, n, dec.BytesParsed())
		}
	})
}
