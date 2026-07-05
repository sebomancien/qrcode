package qrcode

// maskBit reports whether the module at (row, col) is inverted by the given
// mask pattern (0-7). A true result means the data module is flipped.
func maskBit(mask, row, col int) bool {
	switch mask {
	case 0:
		return (row+col)%2 == 0
	case 1:
		return row%2 == 0
	case 2:
		return col%3 == 0
	case 3:
		return (row+col)%3 == 0
	case 4:
		return (row/2+col/3)%2 == 0
	case 5:
		return (row*col)%2+(row*col)%3 == 0
	case 6:
		return ((row*col)%2+(row*col)%3)%2 == 0
	case 7:
		return ((row+col)%2+(row*col)%3)%2 == 0
	}
	return false
}

// applyMask XORs the mask pattern into every non-function module. Applying the
// same mask twice restores the original modules.
func (m *matrix) applyMask(mask int) {
	for r := range m.size {
		for c := range m.size {
			if !m.isFn(r, c) && maskBit(mask, r, c) {
				m.modules[r*m.size+c] = !m.modules[r*m.size+c]
			}
		}
	}
}

// selectMask evaluates all eight masks (with their format information applied)
// and returns the one with the lowest penalty score. The matrix is left with
// its data modules unmasked on return.
func (m *matrix) selectMask(level Level) int {
	best, bestScore := 0, 1<<62
	for mask := range 8 {
		m.applyMask(mask)
		m.drawFormatBits(level, mask)
		if s := m.penalty(); s < bestScore {
			bestScore, best = s, mask
		}
		m.applyMask(mask) // revert data modules
	}
	return best
}

// finder-like 1:1:3:1:1 patterns with four light modules on one side.
var (
	finderPatternA = [11]bool{false, false, false, false, true, false, true, true, true, false, true}
	finderPatternB = [11]bool{true, false, true, true, true, false, true, false, false, false, false}
)

// penalty computes the total penalty score of the current modules using the
// four standard scoring rules.
func (m *matrix) penalty() int {
	const n1, n2, n3, n4 = 3, 3, 40, 10
	size := m.size
	score := 0

	// Rule 1: runs of five or more same-colored modules in each row and column.
	for r := range size {
		score += m.lineRunPenalty(func(k int) bool { return m.at(r, k) }, size, n1)
	}
	for c := range size {
		score += m.lineRunPenalty(func(k int) bool { return m.at(k, c) }, size, n1)
	}

	// Rule 2: 2x2 blocks of a single color.
	for r := range size - 1 {
		for c := range size - 1 {
			v := m.at(r, c)
			if v == m.at(r, c+1) && v == m.at(r+1, c) && v == m.at(r+1, c+1) {
				score += n2
			}
		}
	}

	// Rule 3: finder-like patterns in rows and columns.
	for r := range size {
		for c := 0; c <= size-11; c++ {
			if matchPattern(func(k int) bool { return m.at(r, c+k) }) {
				score += n3
			}
		}
	}
	for c := range size {
		for r := 0; r <= size-11; r++ {
			if matchPattern(func(k int) bool { return m.at(r+k, c) }) {
				score += n3
			}
		}
	}

	// Rule 4: deviation of the dark-module ratio from 50%.
	dark := 0
	for _, v := range m.modules {
		if v {
			dark++
		}
	}
	percent := dark * 100 / (size * size)
	low := percent - percent%5
	d1, d2 := absInt(low-50), absInt(low+5-50)
	if d2 < d1 {
		d1 = d2
	}
	score += (d1 / 5) * n4

	return score
}

// lineRunPenalty scores rule 1 for a single row or column, addressed via get.
func (m *matrix) lineRunPenalty(get func(int) bool, n, n1 int) int {
	score := 0
	runColor := get(0)
	runLen := 1
	for k := 1; k < n; k++ {
		if get(k) == runColor {
			runLen++
		} else {
			if runLen >= 5 {
				score += n1 + (runLen - 5)
			}
			runColor = get(k)
			runLen = 1
		}
	}
	if runLen >= 5 {
		score += n1 + (runLen - 5)
	}
	return score
}

// matchPattern reports whether the 11 modules addressed by get match either
// finder-like pattern.
func matchPattern(get func(int) bool) bool {
	matchA, matchB := true, true
	for i := range 11 {
		v := get(i)
		if v != finderPatternA[i] {
			matchA = false
		}
		if v != finderPatternB[i] {
			matchB = false
		}
	}
	return matchA || matchB
}
