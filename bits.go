package qrcode

// bitBuffer is a growable, big-endian sequence of bits. Bits are packed into
// bytes MSB-first, matching the QR code bit ordering.
type bitBuffer struct {
	data  []byte
	nbits int
}

// len returns the number of bits currently stored.
func (b *bitBuffer) len() int { return b.nbits }

// appendBit appends a single bit (only the least-significant bit of v is used).
func (b *bitBuffer) appendBit(v int) {
	if b.nbits%8 == 0 {
		b.data = append(b.data, 0)
	}
	if v&1 != 0 {
		b.data[b.nbits/8] |= byte(0x80 >> uint(b.nbits%8))
	}
	b.nbits++
}

// appendBits appends the n least-significant bits of v, most-significant first.
func (b *bitBuffer) appendBits(v uint, n int) {
	for i := n - 1; i >= 0; i-- {
		b.appendBit(int((v >> uint(i)) & 1))
	}
}

// bytes returns the underlying byte slice. The final byte is zero-padded when
// nbits is not a multiple of 8.
func (b *bitBuffer) bytes() []byte { return b.data }
