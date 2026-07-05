// Command qrcode generates a QR code as SVG from a string.
//
// Usage:
//
//	qrcode [flags] "content"
//
// The SVG is written to stdout, or to the file given by -o.
//
//	echo hi | qrcode                 # read content from stdin
//	qrcode -level h -size 10 "text"  # high recovery, 10px modules
//	qrcode -o out.svg "https://example.com"
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/sebomancien/qrcode"
)

func main() {
	level := flag.String("level", "m", "error correction level: l, m, q, or h")
	size := flag.Int("size", 8, "pixel size of a single module")
	out := flag.String("o", "", "output file (default: stdout)")
	flag.Parse()

	lvl, err := parseLevel(*level)
	if err != nil {
		fatal(err)
	}

	content := strings.Join(flag.Args(), " ")
	if content == "" {
		// No positional argument: read the content from stdin.
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			fatal(err)
		}
		content = strings.TrimRight(string(b), "\r\n")
	}

	w := os.Stdout
	if *out != "" {
		f, err := os.Create(*out)
		if err != nil {
			fatal(err)
		}
		defer f.Close()
		w = f
	}

	if err := qrcode.WriteSVG(w, content, lvl, *size); err != nil {
		fatal(err)
	}
}

func parseLevel(s string) (qrcode.Level, error) {
	switch strings.ToLower(s) {
	case "l":
		return qrcode.Low, nil
	case "m":
		return qrcode.Medium, nil
	case "q":
		return qrcode.Quartile, nil
	case "h":
		return qrcode.High, nil
	default:
		return 0, fmt.Errorf("invalid level %q (want l, m, q, or h)", s)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "qrcode:", err)
	os.Exit(1)
}
