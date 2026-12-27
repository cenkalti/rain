// Package safebencode decodes bencoded data that comes from untrusted sources.
//
// The bencode library allocates the declared length of a string before reading it and recurses for every nested value.
// A few bytes can make it allocate 2 GB, and deep nesting overflows the stack, which terminates the process.
// This package checks the data before passing it to the library.
package safebencode

import (
	"bytes"
	"errors"
	"io"
	"strconv"

	"github.com/zeebo/bencode"
)

const maxDepth = 100

var (
	errInvalid = errors.New("invalid bencode")
	errTooDeep = errors.New("bencode value is nested too deep")
	errTooLong = errors.New("bencode string is longer than the data")
)

// DecodeBytes decodes the first value in b into v. Data after the first value is ignored.
func DecodeBytes(b []byte, v any) error {
	_, err := DecodePrefix(b, v)
	return err
}

// DecodePrefix is same as DecodeBytes but also returns the length of the first value in b.
func DecodePrefix(b []byte, v any) (int, error) {
	n, err := valueLen(b)
	if err != nil {
		return 0, err
	}
	return n, bencode.DecodeBytes(b[:n], v)
}

// valueLen returns the length of the first value in b.
func valueLen(b []byte) (int, error) {
	var isDict [maxDepth]bool
	var depth, pos int
	for {
		if pos >= len(b) {
			return 0, io.ErrUnexpectedEOF
		}
		if depth > 0 {
			if b[pos] == 'e' {
				pos++
				depth--
				if depth == 0 {
					return pos, nil
				}
				continue
			}
			if isDict[depth-1] {
				n, err := stringLen(b[pos:])
				if err != nil {
					return 0, err
				}
				pos += n
				if pos >= len(b) {
					return 0, io.ErrUnexpectedEOF
				}
			}
		}
		switch c := b[pos]; {
		case c == 'l' || c == 'd':
			if depth == maxDepth {
				return 0, errTooDeep
			}
			isDict[depth] = c == 'd'
			depth++
			pos++
			continue
		case c == 'i':
			end := bytes.IndexByte(b[pos:], 'e')
			if end == -1 {
				return 0, io.ErrUnexpectedEOF
			}
			pos += end + 1
		case '0' <= c && c <= '9':
			n, err := stringLen(b[pos:])
			if err != nil {
				return 0, err
			}
			pos += n
		default:
			return 0, errInvalid
		}
		if depth == 0 {
			return pos, nil
		}
	}
}

// stringLen returns the length of the string at the beginning of b, including its length prefix.
func stringLen(b []byte) (int, error) {
	colon := bytes.IndexByte(b, ':')
	if colon == -1 {
		return 0, errInvalid
	}
	n, err := strconv.ParseInt(string(b[:colon]), 10, 32)
	if err != nil || n < 0 {
		return 0, errInvalid
	}
	start := colon + 1
	if n > int64(len(b)-start) {
		return 0, errTooLong
	}
	return start + int(n), nil
}
