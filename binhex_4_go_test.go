package binhex4

import (
	"bytes"
	"strings"
	"testing"
)

func TestRoundTripEmpty(t *testing.T) {
	encoded := Encode("empty.txt", nil)
	name, data, err := Decode(encoded)
	if err != nil {
		t.Fatalf("Decode returned error: %v", err)
	}
	if name != "empty.txt" {
		t.Fatalf("name = %q, want %q", name, "empty.txt")
	}
	if len(data) != 0 {
		t.Fatalf("data = %v, want empty", data)
	}
}

func TestRoundTripSmall(t *testing.T) {
	want := []byte("hello, binhex")
	encoded := Encode("greeting.txt", want)
	name, got, err := Decode(encoded)
	if err != nil {
		t.Fatalf("Decode returned error: %v", err)
	}
	if name != "greeting.txt" {
		t.Fatalf("name = %q, want %q", name, "greeting.txt")
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("data = %q, want %q", got, want)
	}
}

func TestRoundTripAllByteValues(t *testing.T) {
	want := make([]byte, 256)
	for i := range want {
		want[i] = byte(i)
	}
	encoded := Encode("bytes.bin", want)
	name, got, err := Decode(encoded)
	if err != nil {
		t.Fatalf("Decode returned error: %v", err)
	}
	if name != "bytes.bin" {
		t.Fatalf("name = %q, want %q", name, "bytes.bin")
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("data mismatch: got %d bytes, want %d", len(got), len(want))
	}
}

func TestEncodeStartsWithBanner(t *testing.T) {
	encoded := Encode("a", []byte("x"))
	if !strings.HasPrefix(encoded, banner+"\n") {
		t.Fatalf("encoded output does not start with banner:\n%s", encoded)
	}
}

func TestEncodeEndsWithColon(t *testing.T) {
	encoded := Encode("a", []byte("x"))
	if !strings.HasSuffix(encoded, ":\n") {
		t.Fatalf("encoded output does not end with colon:\n%q", encoded)
	}
}

func TestDecodeRejectsBadCharacter(t *testing.T) {
	// '\x01' is not in the BinHex alphabet.
	_, _, err := Decode(banner + "\n\x01:\n")
	if err == nil {
		t.Fatal("expected error for invalid character")
	}
	if !strings.Contains(err.Error(), "invalid character") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDecodeRejectsMissingTerminator(t *testing.T) {
	// Valid alphabet characters but no ':' terminator.
	_, _, err := Decode(banner + "\n!")
	if err == nil {
		t.Fatal("expected error for missing terminator")
	}
	if !strings.Contains(err.Error(), "terminator") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDecodeRejectsTruncatedHeader(t *testing.T) {
	// Encodes a name length byte of 5 but supplies fewer name bytes.
	// We build the payload manually: length=5, then one byte, then
	// version+type.
	payload := []byte{5, 'a', 0, 0}
	encoded := encodeBits(payload)
	_, _, err := Decode(banner + "\n" + encoded + ":\n")
	if err == nil {
		t.Fatal("expected error for truncated header")
	}
	if !strings.Contains(err.Error(), "header") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNameTruncatedTo63Bytes(t *testing.T) {
	long := strings.Repeat("x", 100)
	encoded := Encode(long, []byte("data"))
	name, _, err := Decode(encoded)
	if err != nil {
		t.Fatalf("Decode returned error: %v", err)
	}
	if len(name) != 63 {
		t.Fatalf("name length = %d, want 63", len(name))
	}
	if name != strings.Repeat("x", 63) {
		t.Fatalf("name = %q, want 63 x's", name)
	}
}

func TestDecodeWithoutBanner(t *testing.T) {
	// A decoder should accept a fragment without the banner line.
	encoded := Encode("frag", []byte("payload"))
	// Strip the banner and the trailing newline.
	body := strings.TrimPrefix(encoded, banner+"\n")
	name, data, err := Decode(body)
	if err != nil {
		t.Fatalf("Decode returned error: %v", err)
	}
	if name != "frag" {
		t.Fatalf("name = %q, want %q", name, "frag")
	}
	if string(data) != "payload" {
		t.Fatalf("data = %q, want %q", data, "payload")
	}
}

func TestLineWrapping(t *testing.T) {
	// Encode enough data to require more than one line.
	data := bytes.Repeat([]byte{0xAB}, 200)
	encoded := Encode("wrap.bin", data)
	lines := strings.Split(strings.TrimRight(encoded, "\n"), "\n")
	if len(lines) < 3 {
		t.Fatalf("expected at least 3 lines, got %d", len(lines))
	}
	for i, line := range lines[1:] {
		if line == ":" {
			continue
		}
		if len(line) > 64 {
			t.Fatalf("line %d has length %d, want <= 64", i+1, len(line))
		}
	}
}

func TestDecodeSkipsWhitespace(t *testing.T) {
	encoded := Encode("ws", []byte("abc"))
	// Insert extra whitespace into the body.
	body := strings.TrimPrefix(encoded, banner+"\n")
	body = "  " + body
	name, data, err := Decode(body)
	if err != nil {
		t.Fatalf("Decode returned error: %v", err)
	}
	if name != "ws" {
		t.Fatalf("name = %q, want %q", name, "ws")
	}
	if string(data) != "abc" {
		t.Fatalf("data = %q, want %q", data, "abc")
	}
}
