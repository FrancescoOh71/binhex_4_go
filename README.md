# binhex_4_go

Encode and decode BinHex 4.0 files, the 7-bit ASCII wrapper used to move
Macintosh files through text-only channels.

```go
package main

import (
	"fmt"

	binhex4 "github.com/example/binhex_4_go"
)

func main() {
	encoded := binhex4.Encode("readme.txt", []byte("hello\n"))
	fmt.Print(encoded)

	name, data, err := binhex4.Decode(encoded)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s: %q\n", name, data)
}
```

## Why this exists

BinHex 4.0 predates MIME and base64 and is still found in old Macintosh
archives. The format mixes a fixed 64-character alphabet with a small
in-band header (a length-prefixed filename plus two reserved bytes) inside
the same bit stream, so a decoder cannot simply strip the banner and
decode base64. This library keeps the whole pipeline in memory: `Encode`
returns a string, `Decode` accepts one, and neither touches the filesystem.

The trade-off is that we emit the canonical banner line unconditionally and
wrap at 64 characters, matching the reference implementation rather than
trying to be configurable. If you need a different banner or line width you
should post-process the output; the encoded bits themselves are unaffected.

## The awkward edge

The filename lives inside the encoded bit stream, not in the surrounding
text, so `Decode` cannot return a name until it has decoded at least the
first byte. `Encode` truncates names longer than 63 bytes because the
format stores the length in a single byte; a name that is exactly 64 bytes
long will come back as 63 bytes after a round trip. Names containing
non-UTF-8 bytes are passed through unchanged.

`Decode` accepts input with or without the banner line, but it still
requires the trailing `:` terminator. A stream that is cut off mid-payload
returns `ErrTruncated` rather than a partial result.
