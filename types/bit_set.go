package types

import (
	"slices"

	protocol "github.com/CoreLightMc/BedrockProtocol"
)

// BitSet is a fixed number of bits, seven of which are sent per byte.
type BitSet struct {
	length int64
	parts  []int64
}

// NewBitSet creates a set. parts are 64 bits each and may be left out.
func NewBitSet(length int64, parts ...[]int64) *BitSet {
	b := &BitSet{length: length, parts: make([]int64, (length+63)/64)}
	if len(parts) > 0 {
		copy(b.parts, parts[0])
	}
	return b
}
func (b *BitSet) Get(i int64) bool { return i < b.length && b.parts[i/64]>>(i%64)&1 != 0 }
func (b *BitSet) Set(i int64, v bool) {
	if v {
		b.parts[i/64] |= 1 << (i % 64)
	} else {
		b.parts[i/64] &^= 1 << (i % 64)
	}
}
func (b *BitSet) GetParts() []int64 { return b.parts }
func (b *BitSet) GetLength() int64  { return b.length }
func (b *BitSet) Equals(o *BitSet) bool {
	return b.length == o.length && slices.Equal(b.parts, o.parts)
}

// BitSet_Read reads a set of a known length.
func BitSet_Read(in *protocol.Reader, length int64) *BitSet {
	b := NewBitSet(length)
	for i := int64(0); i < length; i += 7 {
		v := in.ByteReadUnsigned()
		for j := int64(0); j < 7 && i+j < length; j++ {
			if v>>j&1 != 0 {
				b.Set(i+j, true)
			}
		}
		if v&0x80 == 0 {
			break
		}
	}
	return b
}

// Write writes the first length bits, or all of them.
func (b *BitSet) Write(out *protocol.Writer, length ...int64) {
	n := b.length
	if len(length) > 0 {
		n = length[0]
	}
	for i := int64(0); i < n; i += 7 {
		var v int64
		for j := int64(0); j < 7 && i+j < b.length; j++ {
			if b.Get(i + j) {
				v |= 1 << j
			}
		}
		if i+7 < n {
			v |= 0x80
		}
		out.ByteWriteUnsigned(v)
	}
}
