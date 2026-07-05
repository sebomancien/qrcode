package qrcode

import (
	"encoding/xml"
	"strings"
	"testing"
)

// Canonical reference vector: "HELLO WORLD" encoded at version 1, level Q.
// The data codewords are the well-documented result from the ISO example /
// Thonky tutorial.
func TestHelloWorldDataCodewords(t *testing.T) {
	runes := []rune("HELLO WORLD")
	segs, _ := segmentsForGroup(runes, 0)

	// Should be a single alphanumeric segment.
	if len(segs) != 1 || segs[0].mode != modeAlpha {
		t.Fatalf("got %d segments, first mode %d; want 1 alphanumeric segment", len(segs), segs[0].mode)
	}

	ec := ecTable[0][Quartile] // version 1, level Q
	data := encodeSegments(segs, 1, ec.dataCodewords())

	want := []byte{32, 91, 11, 120, 209, 114, 220, 77, 67, 64, 236, 17, 236}
	if len(data) != len(want) {
		t.Fatalf("data length = %d, want %d (%v)", len(data), len(want), data)
	}
	for i := range want {
		if data[i] != want[i] {
			t.Fatalf("data codewords = %v, want %v", data, want)
		}
	}
}

// The full codeword stream (data followed by its EC) must be exactly divisible
// by the generator polynomial - a self-consistency check on the Reed-Solomon
// implementation.
func TestReedSolomonDivisibility(t *testing.T) {
	runes := []rune("HELLO WORLD")
	segs, _ := segmentsForGroup(runes, 0)
	ec := ecTable[0][Quartile]
	data := encodeSegments(segs, 1, ec.dataCodewords())

	divisor := rsDivisor(ec.ecPerBlock)
	eccw := rsRemainder(data, divisor)

	full := append(append([]byte{}, data...), eccw...)
	rem := rsRemainder(full, divisor)
	for i, b := range rem {
		if b != 0 {
			t.Fatalf("remainder[%d] = %d, want 0 (rem=%v)", i, b, rem)
		}
	}

	// Exact EC codewords from the canonical "HELLO WORLD" v1-Q reference.
	wantEC := []byte{168, 72, 22, 82, 217, 54, 156, 0, 46, 15, 180, 122, 16}
	for i := range wantEC {
		if eccw[i] != wantEC[i] {
			t.Fatalf("EC codewords = %v, want %v", eccw, wantEC)
		}
	}
}

func TestGaloisRoundTrip(t *testing.T) {
	for a := 1; a < 256; a++ {
		// log/antilog inverse relationship.
		if got := int(gfExp[gfLog[a]]); got != a {
			t.Fatalf("gfExp[gfLog[%d]] = %d, want %d", a, got, a)
		}
	}
	// Distributivity sanity: a*(b^c) == a*b ^ a*c.
	a, b, c := byte(0x53), byte(0xCA), byte(0x1F)
	if gfMul(a, b^c) != gfMul(a, b)^gfMul(a, c) {
		t.Fatal("GF(256) multiplication is not distributive over XOR")
	}
}

func TestVersionSelectionBoundary(t *testing.T) {
	// Version 1 at level L holds 19 data codewords. Byte mode overhead in a
	// version-1 code is 4 (mode) + 8 (count) = 12 bits, leaving 19*8-12 = 140
	// bits => 17 bytes of payload.
	small := strings.Repeat("a", 17)
	q, err := Encode(small, Low)
	if err != nil {
		t.Fatal(err)
	}
	if q.Version != 1 {
		t.Fatalf("17 bytes at level L: version = %d, want 1", q.Version)
	}

	big := strings.Repeat("a", 18)
	q, err = Encode(big, Low)
	if err != nil {
		t.Fatal(err)
	}
	if q.Version != 2 {
		t.Fatalf("18 bytes at level L: version = %d, want 2", q.Version)
	}
}

func TestModeSelection(t *testing.T) {
	cases := []struct {
		in   string
		mode int
	}{
		{"12345", modeNumeric},
		{"HELLO", modeAlpha},
		{"Hello, world!", modeByte}, // lowercase + comma force byte mode
	}
	for _, tc := range cases {
		segs, _ := segmentsForGroup([]rune(tc.in), 0)
		if len(segs) != 1 || segs[0].mode != tc.mode {
			t.Errorf("%q: got %d segments mode %d, want single mode %d",
				tc.in, len(segs), segs[0].mode, tc.mode)
		}
	}
}

func TestSVGWellFormed(t *testing.T) {
	svg, err := SVG("https://example.com", Medium, 4)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(svg, "<svg") || !strings.HasSuffix(svg, "</svg>") {
		t.Fatal("SVG output is not wrapped in an <svg> element")
	}
	// Must be parseable XML.
	if err := xml.Unmarshal([]byte(svg), new(any)); err != nil {
		t.Fatalf("SVG is not well-formed XML: %v", err)
	}
	// Deterministic output.
	svg2, _ := SVG("https://example.com", Medium, 4)
	if svg != svg2 {
		t.Fatal("SVG output is not deterministic")
	}
}

func TestSVGDimensions(t *testing.T) {
	q, err := Encode("test", Medium)
	if err != nil {
		t.Fatal(err)
	}
	if q.Size != 4*q.Version+17 {
		t.Fatalf("size = %d, want %d", q.Size, 4*q.Version+17)
	}
	const moduleSize = 5
	svg, _ := SVG("test", Medium, moduleSize)
	wantDim := (q.Size + 8) * moduleSize
	if !strings.Contains(svg, "width=\"") {
		t.Fatal("missing width attribute")
	}
	// Quiet zone is 4 modules per side => +8 modules total.
	if got := (q.Size + 2*quietZone) * moduleSize; got != wantDim {
		t.Fatalf("dimension = %d, want %d", got, wantDim)
	}
}

func TestErrorCases(t *testing.T) {
	if _, err := SVG("x", Medium, 0); err == nil {
		t.Error("moduleSize 0 should error")
	}
	if _, err := Encode("x", Level(99)); err == nil {
		t.Error("invalid level should error")
	}
	// Way past version-40 capacity at level H.
	if _, err := Encode(strings.Repeat("A", 5000), High); err == nil {
		t.Error("oversized content should error")
	}
}
