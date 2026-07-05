package qrcode_test

import (
	"fmt"
	"os"

	"github.com/sebomancien/qrcode"
)

// Generate a QR code as an SVG string.
func ExampleSVG() {
	svg, err := qrcode.SVG("https://example.com", qrcode.Medium, 8)
	if err != nil {
		panic(err)
	}
	fmt.Println(svg[:5])
	// Output: <svg
}

// Write a QR code directly to a file.
func ExampleWriteSVG() {
	f, err := os.CreateTemp("", "qr-*.svg")
	if err != nil {
		panic(err)
	}
	defer os.Remove(f.Name())

	if err := qrcode.WriteSVG(f, "HELLO WORLD", qrcode.High, 10); err != nil {
		panic(err)
	}
	f.Close()
}

// Inspect the raw module matrix instead of rendering to SVG.
func ExampleEncode() {
	q, err := qrcode.Encode("12345", qrcode.Low)
	if err != nil {
		panic(err)
	}
	fmt.Printf("version %d, %dx%d modules\n", q.Version, q.Size, q.Size)
	// Output: version 1, 21x21 modules
}
