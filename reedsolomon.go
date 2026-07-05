package qrcode

// rsDivisor returns the coefficients of the Reed-Solomon divisor (generator)
// polynomial of the given degree, excluding the leading term (which is 1).
// The result has length == degree, highest power first.
func rsDivisor(degree int) []byte {
	result := make([]byte, degree)
	result[degree-1] = 1 // Start with the monomial 1 (i.e. polynomial "x^0").

	// Repeatedly multiply the current polynomial by (x - r), where r is the
	// successive powers of the generator element 2.
	root := byte(1)
	for range degree {
		for j := range degree {
			result[j] = gfMul(result[j], root)
			if j+1 < degree {
				result[j] ^= result[j+1]
			}
		}
		root = gfMul(root, 2)
	}
	return result
}

// rsRemainder computes the Reed-Solomon error correction codewords for data,
// using the precomputed divisor. It returns len(divisor) codewords.
func rsRemainder(data, divisor []byte) []byte {
	result := make([]byte, len(divisor))
	for _, b := range data {
		factor := b ^ result[0]
		copy(result, result[1:])
		result[len(result)-1] = 0
		for i := range result {
			result[i] ^= gfMul(divisor[i], factor)
		}
	}
	return result
}
