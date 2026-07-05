package qrcode

// formatEccBits returns the two-bit error-correction level field used in the
// format information (note this ordering differs from the Level constants).
func formatEccBits(level Level) int {
	switch level {
	case Low:
		return 0b01
	case Medium:
		return 0b00
	case Quartile:
		return 0b11
	case High:
		return 0b10
	}
	return 0
}

// computeFormatBits returns the 15-bit format information for a level and mask:
// a 5-bit data field, a 10-bit BCH error correction remainder, XORed with the
// fixed mask 0x5412.
func computeFormatBits(level Level, mask int) int {
	data := formatEccBits(level)<<3 | mask
	rem := data
	for range 10 {
		rem = (rem << 1) ^ ((rem >> 9) * 0x537)
	}
	return (data<<10 | rem) ^ 0x5412
}

func getBit(v, i int) bool { return (v>>uint(i))&1 != 0 }

// drawFormatBits places the two copies of the 15-bit format information around
// the finder patterns. It is called once per mask candidate.
func (m *matrix) drawFormatBits(level Level, mask int) {
	bits := computeFormatBits(level, mask)
	size := m.size

	// First copy: down the left side of the top-left finder, then along its
	// bottom edge. (row, col) coordinates.
	for i := range 6 {
		m.setFn(i, 8, getBit(bits, i))
	}
	m.setFn(7, 8, getBit(bits, 6))
	m.setFn(8, 8, getBit(bits, 7))
	m.setFn(8, 7, getBit(bits, 8))
	for i := 9; i < 15; i++ {
		m.setFn(8, 14-i, getBit(bits, i))
	}

	// Second copy: along the bottom edge of the top-right finder, then up the
	// right side of the bottom-left finder.
	for i := range 8 {
		m.setFn(8, size-1-i, getBit(bits, i))
	}
	for i := 8; i < 15; i++ {
		m.setFn(size-15+i, 8, getBit(bits, i))
	}
	m.setFn(size-8, 8, true) // module that is always dark
}

// drawVersion places the two copies of the 18-bit version information for
// versions 7 and above. It does not depend on the mask.
func (m *matrix) drawVersion(version int) {
	if version < 7 {
		return
	}
	rem := version
	for range 12 {
		rem = (rem << 1) ^ ((rem >> 11) * 0x1F25)
	}
	bits := version<<12 | rem
	size := m.size
	for i := range 18 {
		bit := getBit(bits, i)
		a := size - 11 + i%3
		b := i / 3
		m.setFn(a, b, bit)
		m.setFn(b, a, bit)
	}
}
