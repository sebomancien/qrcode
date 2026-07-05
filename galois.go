package qrcode

// GF(256) arithmetic for QR codes, using the primitive polynomial
// x^8 + x^4 + x^3 + x^2 + 1 (0x11D) and generator element 2.

var (
	gfExp [512]byte // gfExp[i] = 2^i in GF(256); doubled for index wrap-around
	gfLog [256]byte // gfLog[x] = i such that 2^i == x (gfLog[0] is unused)
)

func init() {
	x := 1
	for i := range 255 {
		gfExp[i] = byte(x)
		gfLog[x] = byte(i)
		x <<= 1
		if x&0x100 != 0 {
			x ^= 0x11D
		}
	}
	// Duplicate so gfExp can be indexed by a sum of two logs without a modulo.
	for i := 255; i < 512; i++ {
		gfExp[i] = gfExp[i-255]
	}
}

// gfMul multiplies two elements of GF(256).
func gfMul(a, b byte) byte {
	if a == 0 || b == 0 {
		return 0
	}
	return gfExp[int(gfLog[a])+int(gfLog[b])]
}
