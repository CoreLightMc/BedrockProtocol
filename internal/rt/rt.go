// Package rt has the small functions that the generated code is written with.
package rt

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"slices"
	"unicode/utf8"

	protocol "github.com/CoreLightMc/BedrockProtocol"
	"github.com/google/uuid"
)

// DecodeError makes the error that reading panics with.
func DecodeError(msg string) *protocol.DecodeError { return &protocol.DecodeError{Msg: msg} }

const UuidNil = "00000000-0000-0000-0000-000000000000"

func UuidFromString(s string) uuid.UUID {
	u, err := uuid.Parse(s)
	if err != nil {
		panic(DecodeError(err.Error()))
	}
	return u
}
func UuidIsValid(s string) bool { return uuid.Validate(s) == nil }

func Ptr[T any](v T) *T { return &v }
func OrZero[T any](p *T) (v T) {
	if p != nil {
		v = *p
	}
	return
}
func Assign[T any](p *T, v T) T { *p = v; return v }
func Clone[T any](v *T) *T {
	if v == nil {
		return nil
	}
	c := *v
	return &c
}
func Is[T any](x any) bool { _, ok := x.(T); return ok }

func Concat(a, b any) string { return fmt.Sprintf("%v%v", a, b) }

func SortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	k := make([]K, 0, len(m))
	for x := range m {
		k = append(k, x)
	}
	slices.Sort(k)
	return k
}
func MapValues[K cmp.Ordered, V any](m map[K]V) []V {
	v := make([]V, 0, len(m))
	for _, k := range SortedKeys(m) {
		v = append(v, m[k])
	}
	return v
}
func ListToMap[V any](l []V) map[int64]V {
	m := make(map[int64]V, len(l))
	for i, v := range l {
		m[int64(i)] = v
	}
	return m
}
func MapGet[K comparable, V any](m map[K]V, k K) *V {
	if v, ok := m[k]; ok {
		return &v
	}
	return nil
}
func ListGet[V any](l []V, i int64) *V {
	if i >= 0 && i < int64(len(l)) {
		return &l[i]
	}
	return nil
}
func Has[K comparable, V any](m map[K]V, k K) bool { _, ok := m[k]; return ok }
func SetMap[K comparable, V any](m *map[K]V, k K, v V) {
	if *m == nil {
		*m = map[K]V{}
	}
	(*m)[k] = v
}
func SetIndex[V any](l *[]V, i int64, v V) {
	if i < 0 || i > int64(len(*l)) {
		panic(DecodeError("list index out of range"))
	}
	if i == int64(len(*l)) {
		*l = append(*l, v)
	} else {
		(*l)[i] = v
	}
}
func MapFilter[K comparable, V any](m map[K]V, f func(V) bool) map[K]V {
	o := map[K]V{}
	for k, v := range m {
		if f(v) {
			o[k] = v
		}
	}
	return o
}
func MapSearch[K cmp.Ordered, V comparable](v V, m map[K]V) *K {
	for _, k := range SortedKeys(m) {
		if m[k] == v {
			return &k
		}
	}
	return nil
}
func ArraySearch[V comparable](v V, l []V) *int64 {
	if i := slices.Index(l, v); i >= 0 {
		return Ptr(int64(i))
	}
	return nil
}
func ArrayMap[A, B any](f func(A) B, l []A) []B {
	o := make([]B, len(l))
	for i, v := range l {
		o[i] = f(v)
	}
	return o
}
func ArrayFill[V any](n int64, v V) []V {
	o := make([]V, n)
	for i := range o {
		o[i] = v
	}
	return o
}
func ConvList[T, S any](l []S) []T {
	o := make([]T, len(l))
	for i, v := range l {
		o[i] = any(v).(T)
	}
	return o
}
func IntsToFloats(l []int64) []float64 {
	o := make([]float64, len(l))
	for i, v := range l {
		o[i] = float64(v)
	}
	return o
}
func Substr(s string, off int64, n ...int64) string {
	if off < 0 {
		off = max(0, int64(len(s))+off)
	}
	s = s[min(off, int64(len(s))):]
	if len(n) > 0 && n[0] < int64(len(s)) {
		if n[0] < 0 {
			return s[:max(0, int64(len(s))+n[0])]
		}
		s = s[:n[0]]
	}
	return s
}
func RuneCount(s string) int64  { return int64(utf8.RuneCountInString(s)) }
func SignInt(v int64) int64     { return int64(int32(v)) }
func UnsignInt(v int64) int64   { return int64(uint32(v)) }
func SignShort(v int64) int64   { return int64(int16(v)) }
func UnsignShort(v int64) int64 { return int64(uint16(v)) }
func SignByte(v int64) int64    { return int64(int8(v)) }
func UnsignByte(v int64) int64  { return int64(uint8(v)) }
func FlipIntEndianness(v int64) int64 {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], uint32(v))
	return int64(int32(binary.BigEndian.Uint32(b[:])))
}
func EnumOrdinal[T comparable](cases []T, v T) int64 { return int64(slices.Index(cases, v)) }
func EnumFromOrdinal[T any](cases []T, i int64, name string) T {
	if i < 0 || i >= int64(len(cases)) {
		panic(DecodeError(fmt.Sprintf("invalid ordinal %d for %s", i, name)))
	}
	return cases[i]
}

func PostInc(p *int64) int64 { *p++; return *p - 1 }
func PostDec(p *int64) int64 { *p--; return *p + 1 }
func PreInc(p *int64) int64  { *p++; return *p }
func PreDec(p *int64) int64  { *p--; return *p }

func BoolToInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
func ArrayPad[V any](l []V, n int64, v V) []V {
	for int64(len(l)) < n {
		l = append(l, v)
	}
	return l
}
func ArraySlice[V any](l []V, off, n int64) []V { return l[off:min(int64(len(l)), off+n)] }
func PtrIs[T comparable](p *T, v T) bool        { return p != nil && *p == v }
