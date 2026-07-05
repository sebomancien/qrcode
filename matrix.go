package qrcode

// matrix is a square grid of modules with a parallel mask marking function
// modules (finders, timing, alignment, format/version info). Function modules
// are never touched by data placement or masking.
type matrix struct {
	size    int
	modules []bool // row-major; true = dark
	fn      []bool // row-major; true = function module
}

func newMatrix(size int) *matrix {
	return &matrix{
		size:    size,
		modules: make([]bool, size*size),
		fn:      make([]bool, size*size),
	}
}

func (m *matrix) at(r, c int) bool   { return m.modules[r*m.size+c] }
func (m *matrix) isFn(r, c int) bool { return m.fn[r*m.size+c] }

func (m *matrix) set(r, c int, dark bool) { m.modules[r*m.size+c] = dark }

// setFn sets a module value and marks it as a function module.
func (m *matrix) setFn(r, c int, dark bool) {
	m.modules[r*m.size+c] = dark
	m.fn[r*m.size+c] = true
}

// buildFunctionPatterns draws the finder patterns, separators, timing
// patterns, and alignment patterns for the given version.
func (m *matrix) buildFunctionPatterns(version int) {
	size := m.size

	// Finder patterns (with separators) at three corners; centers are (3,3),
	// (3,size-4) and (size-4,3).
	m.drawFinder(3, 3)
	m.drawFinder(3, size-4)
	m.drawFinder(size-4, 3)

	// Timing patterns along row 6 and column 6.
	for i := range size {
		if !m.isFn(6, i) {
			m.setFn(6, i, i%2 == 0)
		}
		if !m.isFn(i, 6) {
			m.setFn(i, 6, i%2 == 0)
		}
	}

	// Alignment patterns at the cartesian product of the coordinate list,
	// skipping the three positions that collide with the finder patterns.
	coords := alignmentPatterns[version-1]
	last := len(coords) - 1
	for i, r := range coords {
		for j, c := range coords {
			if (i == 0 && j == 0) || (i == 0 && j == last) || (i == last && j == 0) {
				continue
			}
			m.drawAlignment(r, c)
		}
	}
}

// drawFinder draws a 7x7 finder pattern and its separator, centered at
// (row, col). Cells outside the matrix are ignored.
func (m *matrix) drawFinder(row, col int) {
	for dr := -4; dr <= 4; dr++ {
		for dc := -4; dc <= 4; dc++ {
			r, c := row+dr, col+dc
			if r < 0 || r >= m.size || c < 0 || c >= m.size {
				continue
			}
			dist := max(absInt(dr), absInt(dc))
			m.setFn(r, c, dist != 2 && dist != 4)
		}
	}
}

// drawAlignment draws a 5x5 alignment pattern centered at (row, col).
func (m *matrix) drawAlignment(row, col int) {
	for dr := -2; dr <= 2; dr++ {
		for dc := -2; dc <= 2; dc++ {
			dist := max(absInt(dr), absInt(dc))
			m.setFn(row+dr, col+dc, dist != 1)
		}
	}
}

// placeData writes the interleaved codeword bits into the non-function modules
// in the standard right-to-left, upward/downward zigzag order.
func (m *matrix) placeData(data []byte) {
	size := m.size
	i := 0 // bit index
	for right := size - 1; right >= 1; right -= 2 {
		if right == 6 { // skip the vertical timing column
			right = 5
		}
		for vert := range size {
			for j := range 2 {
				col := right - j
				upward := ((right + 1) & 2) == 0
				row := vert
				if upward {
					row = size - 1 - vert
				}
				if !m.isFn(row, col) && i < len(data)*8 {
					dark := (data[i>>3]>>(7-uint(i&7)))&1 != 0
					m.set(row, col, dark)
					i++
				}
			}
		}
	}
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
