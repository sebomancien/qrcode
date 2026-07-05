// Package qrcode generates QR codes from strings and renders them as SVG,
// using only the Go standard library.
//
// It implements the ISO/IEC 18004 encoding pipeline: automatic segmentation
// into the most compact of numeric, alphanumeric, and byte (UTF-8) modes;
// Reed-Solomon error correction at any of the four recovery levels; automatic
// selection of the smallest fitting version (1-40); data masking; and matrix
// construction.
package qrcode

import "errors"

// Level is a QR code error-correction (recovery) level. Higher levels tolerate
// more damage at the cost of capacity.
type Level int

const (
	Low      Level = iota // ~7% recovery
	Medium                // ~15% recovery
	Quartile              // ~25% recovery
	High                  // ~30% recovery
)

// QRCode is a fully-encoded QR code: a square grid of dark and light modules.
type QRCode struct {
	Version int   // QR version, 1-40
	Level   Level // error-correction level used
	Size    int   // width/height in modules (4*Version + 17)
	Mask    int   // data mask pattern applied, 0-7

	modules []bool // row-major grid; true = dark
}

// Module reports whether the module at column x, row y is dark. Coordinates
// outside the grid report false.
func (q *QRCode) Module(x, y int) bool {
	if x < 0 || y < 0 || x >= q.Size || y >= q.Size {
		return false
	}
	return q.modules[y*q.Size+x]
}

// Encode builds the QR code for content at the given error-correction level,
// automatically choosing the encoding modes and the smallest fitting version.
// It returns an error if the level is invalid or the content is too long to
// fit in a version-40 code at that level.
func Encode(content string, level Level) (*QRCode, error) {
	if level < Low || level > High {
		return nil, errors.New("qrcode: invalid error correction level")
	}

	runes := []rune(content)
	var segsByGroup [3][]segment
	var bitsByGroup [3]int
	for g := range 3 {
		segsByGroup[g], bitsByGroup[g] = segmentsForGroup(runes, g)
	}

	version, ok := selectVersion(bitsByGroup, level)
	if !ok {
		return nil, errors.New("qrcode: content too long to encode")
	}

	ec := ecTable[version-1][level]
	data := encodeSegments(segsByGroup[versionGroup(version)], version, ec.dataCodewords())
	final := interleave(data, ec)

	size := 4*version + 17
	m := newMatrix(size)
	m.buildFunctionPatterns(version)
	m.drawFormatBits(level, 0) // reserve the format area (values set below)
	m.drawVersion(version)
	m.placeData(final)

	mask := m.selectMask(level)
	m.applyMask(mask)
	m.drawFormatBits(level, mask)

	return &QRCode{Version: version, Level: level, Size: size, Mask: mask, modules: m.modules}, nil
}
