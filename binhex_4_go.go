// Package binhex4 implements the BinHex 4.0 encoding used to transfer
// Macintosh files as plain 7-bit ASCII text.
//
// The encoder takes an arbitrary byte slice plus a filename and produces the
// textual BinHex 4.0 representation, including the classic
// "(This file must be converted with BinHex 4.0)" banner line. The decoder
// reverses that process, returning the original bytes and the stored
// filename.
//
// The implementation is deliberately self-contained: it uses only the Go
// standard library and performs no I/O of its own. Callers decide where the
// text goes.
package binhex4

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
)

// banner is the mandatory first line of every BinHex 4.0 file. Decoders that
// follow the original specification skip everything up to and including this
// line, so we emit it verbatim.
const banner = "(This file must be converted with BinHex 4.0)"

// alphabet is the 64-character BinHex 4.0 encoding alphabet. The order is
// fixed by the specification and is not the same as standard base64.
const alphabet = "!\"#$%&'()*+,-012345689@ABCDEFGHIJKLMNPQRSTUVXYZ[`abcdefhijklmpqr"

// reverse maps an alphabet byte to its 6-bit value. Built once at init time so
// decoding does not need a linear scan per character.
var reverse [256]int8

func init() {
	for i := range reverse {
		reverse[i] = -1
	}
	for i := 0; i < len(alphabet); i++ {
		reverse[alphabet[i]] = int8(i)
	}
}

// ErrBadHeader is returned when the input does not begin with the BinHex 4.0
// banner line.
var ErrBadHeader = errors.New("binhex4: missing BinHex 4.0 header")

// ErrBadCharacter is returned when the encoded text contains a byte that is
// not part of the BinHex 4.0 alphabet.
var ErrBadCharacter = errors.New("binhex4: invalid character in encoded data")

// ErrTruncated is returned when the encoded data ends before a complete unit
// of six bits can be read.
var ErrTruncated = errors.New("binhex4: truncated encoded data")

// Encode converts data into a BinHex 4.0 text representation. The name is
// stored inside the encoded stream so a decoder can recover it; it is
// truncated to 63 bytes because the format stores the length in a single
// byte.
//
// The returned string includes the banner line, the encoded payload wrapped
// at 64 characters per line, and the trailing colon terminator. Lines are
// separated by '\n'.
func Encode(name string, data []byte) string {
	if len(name) > 63 {
		name = name[:63]
	}

	// The payload begins with a single length byte for the name, followed by
	// the name itself, followed by a version byte and a type byte. These
	// header bytes are part of the encoded stream, not the outer framing.
	payload := make([]byte, 0, 3+len(name)+len(data))
	payload = append(payload, byte(len(name)))
	payload = append(payload, name...)
	payload = append(payload, 0) // version
	payload = append(payload, 0) // type
	payload = append(payload, data...)

	encoded := encodeBits(payload)

	var b strings.Builder
	b.WriteString(banner)
	b.WriteByte('\n')

	// The specification wraps the encoded text at 64 characters per line,
	// with a final ':' marking the end of the data.
	const lineLen = 64
	for i := 0; i < len(encoded); i += lineLen {
		end := i + lineLen
		if end > len(encoded) {
			end = len(encoded)
		}
		b.WriteString(encoded[i:end])
		b.WriteByte('\n')
	}
	b.WriteString(":\n")
	return b.String()
}

// encodeBits turns a byte slice into the BinHex 4.0 alphabet. It works on
// groups of three input bytes producing four output characters; a trailing
// group of one or two bytes is padded with zero bits, matching the reference
// implementation.
func encodeBits(data []byte) string {
	var b strings.Builder
	// Each group of 3 bytes becomes 4 characters (24 bits -> 4 x 6 bits).
	for i := 0; i < len(data); i += 3 {
		var n uint32
		rem := len(data) - i
		if rem >= 3 {
			n = uint32(data[i])<<16 | uint32(data[i+1])<<8 | uint32(data[i+2])
			b.WriteByte(alphabet[(n>>18)&0x3f])
			b.WriteByte(alphabet[(n>>12)&0x3f])
			b.WriteByte(alphabet[(n>>6)&0x3f])
			b.WriteByte(alphabet[n&0x3f])
		} else if rem == 2 {
			n = uint32(data[i])<<16 | uint32(data[i+1])<<8
			b.WriteByte(alphabet[(n>>18)&0x3f])
			b.WriteByte(alphabet[(n>>12)&0x3f])
			b.WriteByte(alphabet[(n>>6)&0x3f])
		} else {
			n = uint32(data[i]) << 16
			b.WriteByte(alphabet[(n>>18)&0x3f])
			b.WriteByte(alphabet[(n>>12)&0x3f])
		}
	}
	return b.String()
}

// Decode parses a BinHex 4.0 text representation and returns the stored
// filename together with the decoded data. The input may contain the banner
// line or not: leading whitespace and any text before the first alphabet
// character is skipped. A trailing ':' terminates the data.
func Decode(text string) (string, []byte, error) {
	// Strip the banner if present. The original format requires it, but
	// being lenient here costs nothing and makes the decoder usable on
	// fragments.
	trimmed := strings.TrimSpace(text)
	if strings.HasPrefix(trimmed, banner) {
		trimmed = strings.TrimPrefix(trimmed, banner)
	}

	// Collect only characters that belong to the alphabet, stopping at the
	// ':' terminator.
	var filtered []byte
	terminated := false
	for i := 0; i < len(trimmed); i++ {
		c := trimmed[i]
		if c == ':' {
			terminated = true
			break
		}
		if c == '\n' || c == '\r' || c == ' ' || c == '\t' {
			continue
		}
		if reverse[c] < 0 {
			return "", nil, fmt.Errorf("%w: %q", ErrBadCharacter, c)
		}
		filtered = append(filtered, c)
	}

	if !terminated {
		return "", nil, fmt.Errorf("%w: no ':' terminator", ErrTruncated)
	}

	decoded, err := decodeBits(filtered)
	if err != nil {
		return "", nil, err
	}

	if len(decoded) < 1 {
		return "", nil, fmt.Errorf("%w: no name length", ErrTruncated)
	}
	nameLen := int(decoded[0])
	if len(decoded) < 1+nameLen+2 {
		return "", nil, fmt.Errorf("%w: header shorter than declared name", ErrTruncated)
	}
	name := string(decoded[1 : 1+nameLen])
	// Skip version and type bytes.
	data := decoded[1+nameLen+2:]
	return name, data, nil
}

// decodeBits reverses encodeBits. It processes four characters at a time
// into three bytes, discarding the padding on the final group.
func decodeBits(chars []byte) ([]byte, error) {
	var out bytes.Buffer
	for i := 0; i < len(chars); i += 4 {
		rem := len(chars) - i
		if rem < 2 {
			return nil, fmt.Errorf("%w: dangling character", ErrTruncated)
		}
		var n uint32
		n = uint32(reverse[chars[i]]) << 18
		n |= uint32(reverse[chars[i+1]]) << 12
		if rem >= 3 {
			n |= uint32(reverse[chars[i+2]]) << 6
		}
		if rem >= 4 {
			n |= uint32(reverse[chars[i+3]])
		}
		out.WriteByte(byte(n >> 16))
		if rem >= 3 {
			out.WriteByte(byte(n >> 8))
		}
		if rem >= 4 {
			out.WriteByte(byte(n))
		}
	}
	return out.Bytes(), nil
}
