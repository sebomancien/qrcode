package qrcode

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

// quietZone is the mandatory light border around a QR code, in modules.
const quietZone = 4

// SVG encodes content at the given level and returns the QR code as a complete
// SVG document. moduleSize is the pixel size of a single module and must be at
// least 1. The output is black modules on a white background with a standard
// four-module quiet zone.
func SVG(content string, level Level, moduleSize int) (string, error) {
	var b strings.Builder
	if err := WriteSVG(&b, content, level, moduleSize); err != nil {
		return "", err
	}
	return b.String(), nil
}

// WriteSVG encodes content and writes the SVG document to w. See SVG for the
// rendering details.
func WriteSVG(w io.Writer, content string, level Level, moduleSize int) error {
	if moduleSize < 1 {
		return errors.New("qrcode: moduleSize must be >= 1")
	}
	q, err := Encode(content, level)
	if err != nil {
		return err
	}

	dim := (q.Size + 2*quietZone) * moduleSize

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" `+
		`viewBox="0 0 %d %d" shape-rendering="crispEdges">`, dim, dim, dim, dim)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#ffffff"/>`, dim, dim)
	b.WriteString(`<path fill="#000000" d="`)

	// Coalesce consecutive dark modules in each row into a single rectangle to
	// keep the output compact.
	for y := 0; y < q.Size; y++ {
		for x := 0; x < q.Size; {
			if !q.Module(x, y) {
				x++
				continue
			}
			run := 1
			for x+run < q.Size && q.Module(x+run, y) {
				run++
			}
			px := (x + quietZone) * moduleSize
			py := (y + quietZone) * moduleSize
			w := run * moduleSize
			fmt.Fprintf(&b, "M%d %dh%dv%dh-%dz", px, py, w, moduleSize, w)
			x += run
		}
	}

	b.WriteString(`"/></svg>`)
	_, err = io.WriteString(w, b.String())
	return err
}
