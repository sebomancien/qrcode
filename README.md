# qrcode

A dependency-free Go package that generates QR codes from strings and renders
them as SVG. It uses only the Go standard library.

> [!CAUTION]
> This repository was entirely written by AI as a no dependency QR code writer for my other projects.
> It is not recommended to use this package for serious projects.

## Features

- **Automatic mode selection** - segments the input into the most compact mix
  of numeric, alphanumeric, and byte (UTF-8) modes.
- **All four error-correction levels** - L, M, Q, H.
- **Automatic version selection** - picks the smallest fitting version (1–40).
- **Minimal SVG output** - black modules on white with a standard four-module
  quiet zone and a single pixels-per-module size parameter.

## Install

```sh
go get github.com/sebomancien/qrcode
```

## Usage

```go
package main

import (
	"os"

	"github.com/sebomancien/qrcode"
)

func main() {
	// Render directly to a string.
	svg, err := qrcode.SVG("https://example.com", qrcode.Medium, 8)
	if err != nil {
		panic(err)
	}
	_ = svg

	// Or write straight to a file (or any io.Writer).
	f, _ := os.Create("qr.svg")
	defer f.Close()
	qrcode.WriteSVG(f, "HELLO WORLD", qrcode.High, 8)
}
```

`SVG` and `WriteSVG` take:

- `content` - the string to encode (any UTF-8 text).
- `level` - one of `qrcode.Low`, `qrcode.Medium`, `qrcode.Quartile`,
  `qrcode.High` (≈7%, 15%, 25%, 30% recovery).
- `moduleSize` - the pixel size of a single module (≥ 1).

To work with the raw module grid instead of SVG, use `Encode`:

```go
q, err := qrcode.Encode("HELLO WORLD", qrcode.Quartile)
// q.Version, q.Size, q.Mask, and q.Module(x, y) bool
```

## Command line

A small CLI is provided under `cmd/qrcode`:

```sh
go run ./cmd/qrcode -level h -size 10 -o qr.svg "https://example.com"
echo "hello" | go run ./cmd/qrcode        # read stdin, write SVG to stdout
```

Sample output SVGs are in the [`examples/`](examples) directory.

## Implementation

The package implements the ISO/IEC 18004 encoding pipeline: data segmentation
and bit encoding, Reed-Solomon error correction over GF(256), matrix
construction (finder/timing/alignment patterns), data masking with penalty
scoring, and format/version information. It has no third-party dependencies.
