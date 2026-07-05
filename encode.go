package qrcode

import "unicode/utf8"

// QR data-encoding modes and their 4-bit mode indicators.
const (
	modeNumeric = 0x1
	modeAlpha   = 0x2
	modeByte    = 0x4
)

// segment is a run of the input encoded in a single mode.
type segment struct {
	mode  int
	chars []rune
}

// versionGroup returns the size class (0,1,2) that determines the width of the
// character-count indicator: versions 1-9, 10-26, and 27-40 respectively.
func versionGroup(v int) int {
	switch {
	case v <= 9:
		return 0
	case v <= 26:
		return 1
	default:
		return 2
	}
}

// charCountBitsGroup returns the character-count indicator width in bits for a
// mode and version group.
func charCountBitsGroup(mode, group int) int {
	switch mode {
	case modeNumeric:
		return [3]int{10, 12, 14}[group]
	case modeAlpha:
		return [3]int{9, 11, 13}[group]
	default: // modeByte
		return [3]int{8, 16, 16}[group]
	}
}

// charCountBits returns the character-count indicator width for a version.
func charCountBits(mode, version int) int {
	return charCountBitsGroup(mode, versionGroup(version))
}

func isNumeric(r rune) bool { return r >= '0' && r <= '9' }
func isAlpha(r rune) bool   { return alphanumericValue(r) >= 0 }

// segmentsForGroup computes an optimal (minimum-bit) segmentation of runes for
// the given version group, and returns the segments together with the total
// number of encoded bits (mode indicators + count indicators + payloads,
// excluding terminator and padding).
func segmentsForGroup(runes []rune, group int) ([]segment, int) {
	n := len(runes)
	if n == 0 {
		return nil, 0
	}

	byteLen := make([]int, n)
	for i, r := range runes {
		byteLen[i] = utf8.RuneLen(r)
	}

	const inf = 1 << 60
	dp := make([]int, n+1)      // dp[i] = min bits to encode runes[i:]
	bestEnd := make([]int, n+1) // exclusive end of the segment chosen at i
	bestMode := make([]int, n+1)

	for i := n - 1; i >= 0; i-- {
		dp[i] = inf
		for _, m := range [3]int{modeNumeric, modeAlpha, modeByte} {
			ccBits := charCountBitsGroup(m, group)
			maxCount := (1 << ccBits) - 1
			count := 0 // characters (numeric/alpha) or bytes (byte mode)
			for end := i; end < n; end++ {
				r := runes[end]
				if m == modeNumeric && !isNumeric(r) {
					break
				}
				if m == modeAlpha && !isAlpha(r) {
					break
				}
				if m == modeByte {
					count += byteLen[end]
				} else {
					count++
				}
				if count > maxCount {
					break
				}

				chars := end - i + 1
				var payload int
				switch m {
				case modeNumeric:
					payload = 10 * (chars / 3)
					switch chars % 3 {
					case 1:
						payload += 4
					case 2:
						payload += 7
					}
				case modeAlpha:
					payload = 11*(chars/2) + 6*(chars%2)
				default: // modeByte
					payload = 8 * count
				}

				cost := 4 + ccBits + payload + dp[end+1]
				if cost < dp[i] {
					dp[i] = cost
					bestEnd[i] = end + 1
					bestMode[i] = m
				}
			}
		}
	}

	var segs []segment
	for i := 0; i < n; {
		e := bestEnd[i]
		segs = append(segs, segment{mode: bestMode[i], chars: runes[i:e]})
		i = e
	}
	return segs, dp[0]
}

// selectVersion returns the smallest version (1-40) whose data capacity at the
// given level can hold the encoded bits for its version group.
func selectVersion(bitsByGroup [3]int, level Level) (int, bool) {
	for v := 1; v <= 40; v++ {
		capacityBits := ecTable[v-1][level].dataCodewords() * 8
		if bitsByGroup[versionGroup(v)] <= capacityBits {
			return v, true
		}
	}
	return 0, false
}

// encodeSegments builds the data codeword byte stream for a chosen version:
// the segment bitstream, terminator, bit padding, and alternating pad bytes.
func encodeSegments(segs []segment, version, dataCodewords int) []byte {
	bb := &bitBuffer{}
	for _, s := range segs {
		bb.appendBits(uint(s.mode), 4)
		cc := charCountBits(s.mode, version)
		switch s.mode {
		case modeNumeric:
			bb.appendBits(uint(len(s.chars)), cc)
			encodeNumeric(bb, s.chars)
		case modeAlpha:
			bb.appendBits(uint(len(s.chars)), cc)
			encodeAlpha(bb, s.chars)
		default: // modeByte
			raw := []byte(string(s.chars))
			bb.appendBits(uint(len(raw)), cc)
			for _, by := range raw {
				bb.appendBits(uint(by), 8)
			}
		}
	}

	// Terminator: up to four zero bits, truncated if capacity is nearly full.
	capacityBits := dataCodewords * 8
	if term := capacityBits - bb.len(); term > 0 {
		if term > 4 {
			term = 4
		}
		bb.appendBits(0, term)
	}
	// Pad to a byte boundary.
	if rem := bb.len() % 8; rem != 0 {
		bb.appendBits(0, 8-rem)
	}

	// Pad with the alternating bytes 0xEC / 0x11 up to the data capacity.
	data := bb.bytes()
	for pad := 0; len(data) < dataCodewords; pad++ {
		if pad%2 == 0 {
			data = append(data, 0xEC)
		} else {
			data = append(data, 0x11)
		}
	}
	return data
}

func encodeNumeric(bb *bitBuffer, chars []rune) {
	for i := 0; i < len(chars); i += 3 {
		end := min(i+3, len(chars))
		val := 0
		for _, c := range chars[i:end] {
			val = val*10 + int(c-'0')
		}
		bits := 10
		switch end - i {
		case 1:
			bits = 4
		case 2:
			bits = 7
		}
		bb.appendBits(uint(val), bits)
	}
}

func encodeAlpha(bb *bitBuffer, chars []rune) {
	for i := 0; i < len(chars); i += 2 {
		if i+1 < len(chars) {
			v := alphanumericValue(chars[i])*45 + alphanumericValue(chars[i+1])
			bb.appendBits(uint(v), 11)
		} else {
			bb.appendBits(uint(alphanumericValue(chars[i])), 6)
		}
	}
}

// interleave splits the data codewords into the version's error-correction
// blocks, generates the EC codewords for each, and interleaves data and EC
// codewords into the final byte stream placed in the matrix.
func interleave(data []byte, ec ecBlock) []byte {
	nb := ec.numBlocks()
	blocks := make([][]byte, nb)
	eccs := make([][]byte, nb)
	divisor := rsDivisor(ec.ecPerBlock)

	idx := 0
	for b := range nb {
		dc := ec.dataPerBlk1
		if b >= ec.numBlocks1 {
			dc = ec.dataPerBlk2
		}
		blocks[b] = data[idx : idx+dc]
		idx += dc
		eccs[b] = rsRemainder(blocks[b], divisor)
	}

	result := make([]byte, 0, len(data)+nb*ec.ecPerBlock)
	maxData := max(ec.dataPerBlk1, ec.dataPerBlk2)
	for i := range maxData {
		for b := range nb {
			if i < len(blocks[b]) {
				result = append(result, blocks[b][i])
			}
		}
	}
	for i := range ec.ecPerBlock {
		for b := range nb {
			result = append(result, eccs[b][i])
		}
	}
	return result
}
