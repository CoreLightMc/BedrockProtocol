package types

import (
	"fmt"
	"strconv"

	protocol "github.com/CoreLightMc/BedrockProtocol"
	"github.com/CoreLightMc/BedrockProtocol/internal/rt"
	"github.com/google/uuid"
)

// The parts of CommonTypes that Go's types need to be different.

func CommonTypes_GetUUID(in *protocol.Reader) (u uuid.UUID) {
	b := in.ReadByteArray(16)
	for i := 0; i < 8; i++ {
		u[7-i], u[15-i] = b[i], b[8+i]
	}
	return
}
func CommonTypes_PutUUID(out *protocol.Writer, u uuid.UUID) {
	for i := 7; i >= 0; i-- {
		out.ByteWriteUnsigned(int64(u[i]))
	}
	for i := 15; i >= 8; i-- {
		out.ByteWriteUnsigned(int64(u[i]))
	}
}

// The Ref variants are for types that can be nil themselves.

func CommonTypes_ReadOptional[T any](in *protocol.Reader, f func(*protocol.Reader) T) *T {
	if CommonTypes_GetBool(in) {
		return rt.Ptr(f(in))
	}
	return nil
}
func CommonTypes_ReadOptionalRef[T any](in *protocol.Reader, f func(*protocol.Reader) T) (v T) {
	if CommonTypes_GetBool(in) {
		v = f(in)
	}
	return
}
func CommonTypes_WriteOptional[T any](out *protocol.Writer, v *T, f func(*protocol.Writer, T)) {
	CommonTypes_PutBool(out, v != nil)
	if v != nil {
		f(out, *v)
	}
}
func CommonTypes_WriteOptionalRef[T comparable](out *protocol.Writer, v T, f func(*protocol.Writer, T)) {
	var zero T
	CommonTypes_PutBool(out, v != zero)
	if v != zero {
		f(out, v)
	}
}
func CommonTypes_ReadDoubleOptional[T any](in *protocol.Reader, f func(*protocol.Reader) T) *T {
	CommonTypes_ReadDummyOptional(in)
	return CommonTypes_ReadOptional(in, f)
}
func CommonTypes_ReadDoubleOptionalRef[T any](in *protocol.Reader, f func(*protocol.Reader) T) T {
	CommonTypes_ReadDummyOptional(in)
	return CommonTypes_ReadOptionalRef(in, f)
}
func CommonTypes_WriteDoubleOptional[T any](out *protocol.Writer, v *T, f func(*protocol.Writer, T)) {
	CommonTypes_WriteDummyOptional(out)
	CommonTypes_WriteOptional(out, v, f)
}
func CommonTypes_WriteDoubleOptionalRef[T comparable](out *protocol.Writer, v T, f func(*protocol.Writer, T)) {
	CommonTypes_WriteDummyOptional(out)
	CommonTypes_WriteOptionalRef(out, v, f)
}

func readN[T any](in *protocol.Reader, n int64, f func(*protocol.Reader) T) []T {
	l := make([]T, 0, min(n, in.GetUnreadLength(), 4096)) // the count comes from the client: do not trust it with memory
	for ; n > 0; n-- {
		l = append(l, f(in))
	}
	return l
}

// CommonTypes_ReadList reads a list with its length. A negative maxCount means no limit.
func CommonTypes_ReadList[T any](in *protocol.Reader, f func(*protocol.Reader) T, maxCount int64) []T {
	n := in.VarIntReadUnsignedInt()
	if maxCount >= 0 && n > maxCount {
		panic(rt.DecodeError(fmt.Sprintf("list of %d is longer than %d", n, maxCount)))
	}
	return readN(in, n, f)
}
func CommonTypes_WriteList[T any](out *protocol.Writer, l []T, f func(*protocol.Writer, T)) {
	out.VarIntWriteUnsignedInt(int64(len(l)))
	for _, v := range l {
		f(out, v)
	}
}
func CommonTypes_LegacyReadList[T any](in *protocol.Reader, protocolId int64, f func(*protocol.Reader) T) []T {
	if protocolId >= protocol.PROTOCOL_1_26_40 {
		return CommonTypes_ReadList(in, f, -1)
	}
	return readN(in, in.LEReadUnsignedInt(), f)
}
func CommonTypes_LegacyColorFromString(s string) Color {
	if len(s) >= 2 && len(s) <= 9 && s[0] == '#' {
		if v, err := strconv.ParseUint(s[1:], 16, 32); err == nil {
			return Color_FromARGB(int64(v))
		}
	}
	return Color{}
}
func CommonTypes_ReadMetadataProperty(in *protocol.Reader, t int64) MetadataProperty {
	switch t {
	case ByteMetadataProperty_ID:
		return ByteMetadataProperty_Read(in)
	case ShortMetadataProperty_ID:
		return ShortMetadataProperty_Read(in)
	case IntMetadataProperty_ID:
		return IntMetadataProperty_Read(in)
	case FloatMetadataProperty_ID:
		return FloatMetadataProperty_Read(in)
	case StringMetadataProperty_ID:
		return StringMetadataProperty_Read(in)
	case CompoundTagMetadataProperty_ID:
		return CompoundTagMetadataProperty_Read(in)
	case BlockPosMetadataProperty_ID:
		return BlockPosMetadataProperty_Read(in)
	case LongMetadataProperty_ID:
		return LongMetadataProperty_Read(in)
	case Vec3MetadataProperty_ID:
		return Vec3MetadataProperty_Read(in)
	}
	panic(rt.DecodeError(fmt.Sprintf("unknown entity metadata type %d", t)))
}
