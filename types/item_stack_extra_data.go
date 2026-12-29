package types

import (
	"fmt"

	protocol "github.com/CoreLightMc/BedrockProtocol"
	"github.com/CoreLightMc/BedrockProtocol/internal/rt"
	"github.com/CoreLightMc/BedrockProtocol/nbt"
)

// ItemStackExtraData is the part of an item with its NBT.
type ItemStackExtraData struct {
	Nbt                    *nbt.Compound
	CanPlaceOn, CanDestroy []string
	// BlockingTick is only sent for shields.
	BlockingTick *int64
}

// ItemStackExtraData_Read reads the extra data of an item. Shields have one field more.
func ItemStackExtraData_Read(in *protocol.Reader, shield bool) *ItemStackExtraData {
	d := &ItemStackExtraData{}
	if n := in.LEReadSignedShort(); n == -1 {
		if v := in.ByteReadUnsigned(); v != 1 {
			panic(rt.DecodeError(fmt.Sprintf("unexpected NBT version %d", v)))
		}
		c, n, err := nbt.ReadCompound(in.Rest(), nbt.LittleEndian)
		if err != nil {
			panic(rt.DecodeError(err.Error()))
		}
		in.Skip(n)
		d.Nbt = c
	} else if n != 0 {
		panic(rt.DecodeError(fmt.Sprintf("unexpected NBT length %d", n)))
	}
	list := func() (l []string) {
		for n := in.LEReadUnsignedInt(); n > 0; n-- {
			l = append(l, in.ReadByteArray(in.LEReadUnsignedShort()))
		}
		return
	}
	d.CanPlaceOn, d.CanDestroy = list(), list()
	if shield {
		d.BlockingTick = rt.Ptr(in.LEReadSignedLong())
	}
	return d
}

// Write writes the extra data.
func (d *ItemStackExtraData) Write(out *protocol.Writer) {
	if d.Nbt != nil {
		out.LEWriteSignedShort(-1)
		out.ByteWriteUnsigned(1)
		out.Append(func(b []byte) []byte { return nbt.Append(b, d.Nbt, nbt.LittleEndian) })
	} else {
		out.LEWriteSignedShort(0)
	}
	for _, l := range [][]string{d.CanPlaceOn, d.CanDestroy} {
		out.LEWriteUnsignedInt(int64(len(l)))
		for _, s := range l {
			out.LEWriteUnsignedShort(int64(len(s)))
			out.WriteByteArray(s)
		}
	}
	if d.BlockingTick != nil {
		out.LEWriteSignedLong(*d.BlockingTick)
	}
}
