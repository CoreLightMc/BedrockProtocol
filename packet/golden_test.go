package packet

import (
	"bytes"
	"crypto/sha256"
	"flag"
	"fmt"
	"hash"
	"math/rand"
	"os"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	protocol "github.com/CoreLightMc/BedrockProtocol"
	"github.com/CoreLightMc/BedrockProtocol/nbt"
	"github.com/CoreLightMc/BedrockProtocol/types"
)

var update = flag.Bool("update", false, "write testdata/golden.txt anew instead of comparing with it")

// The golden file has a hash of what every packet looks like in every version: of packets that were filled with values and
// written, and of data that was read and written again, with all errors. A change in it means that players of these
// versions get or send something else than before.
//
// After a wanted change: go test ./packet -run TestGolden -update, and look at which lines changed.
func TestGolden(t *testing.T) {
	const file = "testdata/golden.txt"
	got := golden()
	if *update {
		if err := os.WriteFile(file, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{}
	for _, l := range strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n") {
		want[l] = true
	}
	n := 0
	for _, l := range strings.Split(got, "\n") {
		if !want[l] {
			if n++; n < 20 {
				t.Errorf("changed: %s", l)
			}
		}
		delete(want, l)
	}
	for l := range want {
		if n++; n < 20 {
			t.Errorf("gone: %s", l)
		}
	}
	if n > 0 {
		t.Errorf("%d lines differ", n)
	}
}

func golden() string {
	ids := make([]int64, 0, len(packets))
	for id := range packets {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	versions := slices.Clone(protocol.ACCEPTED_PROTOCOL)
	slices.Sort(versions)

	sums := map[int64][]hash.Hash{}
	k := &known{impl: map[reflect.Type]map[string]reflect.Value{}, values: map[reflect.Type]map[string]reflect.Value{}}
	for _, id := range ids {
		r := rand.New(rand.NewSource(id))
		hs := make([]hash.Hash, len(versions))
		for i := range hs {
			hs[i] = sha256.New()
		}
		sums[id] = hs
		for n := range 60 {
			buf := make([]byte, 40+n*8)
			r.Read(buf)
			for i := range buf { // mostly small numbers, to get past lengths and types
				if r.Intn(8) > n%4 {
					buf[i] &= 3
				}
			}
			for i, v := range versions {
				pk := readAgain(hs[i], id, buf, v)
				if pk != nil {
					k.learn(reflect.ValueOf(pk), 0)
				}
			}
		}
	}
	k.sort()
	for _, id := range ids {
		r := rand.New(rand.NewSource(id))
		for n := range 100 {
			pk := packets[id].new()
			k.fill(reflect.ValueOf(pk).Elem(), r, 0, n%2 == 0)
			for i, v := range versions {
				w := protocol.NewWriter()
				err := Encode(w, pk, v)
				fmt.Fprintf(sums[id][i], "write %x %s\n", w.Bytes(), text(err))
				if err == nil {
					in := protocol.NewReader(w.Bytes())
					in.VarIntReadUnsignedInt()
					readAgain(sums[id][i], id, w.Bytes()[in.GetOffset():], v)
				}
			}
		}
	}

	var out strings.Builder
	for _, id := range ids {
		fmt.Fprintf(&out, "%s %#x serverbound=%t", packets[id].new().PacketName(), id, packets[id].serverbound)
		last := ""
		for i, v := range versions {
			if s := fmt.Sprintf("%x", sums[id][i].Sum(nil)[:8]); s != last {
				fmt.Fprintf(&out, "\n\t%s from %d: %s", packets[id].new().PacketName(), v, s)
				last = s
			}
		}
		out.WriteString("\n")
	}
	return out.String()
}

// readAgain reads a packet and writes what was read, and puts all that happens into the hash.
func readAgain(h hash.Hash, id int64, data []byte, v int64) Packet {
	w := protocol.NewWriter()
	w.VarIntWriteUnsignedInt(id)
	pk, err := Decode(append(bytes.Clone(w.Bytes()), data...), v, false)
	fmt.Fprintf(h, "read %s\n", text(err))
	if pk == nil {
		return nil
	}
	w = protocol.NewWriter()
	err = Encode(w, pk, v)
	fmt.Fprintf(h, "again %x %s\n", w.Bytes(), text(err))
	return pk
}

func text(err error) string {
	if err == nil {
		return ""
	}
	return bare(err.Error())
}

// bare leaves out package names, which are in the messages of failed conversions.
func bare(s string) string {
	return strings.NewReplacer("protocol.", "", "types.", "", "packet.", "").Replace(s)
}

// known are the types that were found behind interfaces, and the values of enums.
type known struct {
	impl, values map[reflect.Type]map[string]reflect.Value
	list         map[reflect.Type][]reflect.Value
	complete     map[reflect.Type]bool
}

func (k *known) add(m map[reflect.Type]map[string]reflect.Value, t reflect.Type, name string, v reflect.Value) {
	if m[t] == nil {
		m[t] = map[string]reflect.Value{}
	}
	if _, ok := m[t][name]; !ok {
		m[t][name] = v
	}
}

func (k *known) learn(v reflect.Value, depth int) {
	if depth > 12 {
		return
	}
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			k.learn(v.Elem(), depth+1)
		}
	case reflect.Interface:
		if !v.IsNil() {
			k.add(k.impl, v.Type(), bare(v.Elem().Type().String()), v.Elem())
			k.learn(v.Elem(), depth+1)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				k.learn(v.Field(i), depth+1)
			}
		}
	case reflect.Slice:
		for i := range min(v.Len(), 4) {
			k.learn(v.Index(i), depth+1)
		}
	case reflect.Map:
		it := v.MapRange()
		for it.Next() {
			k.learn(it.Value(), depth+1)
		}
	case reflect.String, reflect.Int64:
		if v.Type().PkgPath() != "" {
			k.add(k.values, v.Type(), fmt.Sprintf("%v/%v", v.Kind(), v.Interface()), v)
		}
	}
}

// implementers adds the types that fit an interface but weren't in any packet that could be read.
func (k *known) implementers(t reflect.Type) {
	found := map[string]reflect.Value{}
	for _, x := range allTypes {
		if v := reflect.ValueOf(x); v.Type().Implements(t) {
			found[bare(v.Type().String())] = v
		}
	}
	for _, v := range k.list[t] {
		found[bare(v.Type().String())] = v
	}
	names := make([]string, 0, len(found))
	for n := range found {
		names = append(names, n)
	}
	sort.Strings(names)
	k.list[t] = nil
	for _, n := range names {
		k.list[t] = append(k.list[t], found[n])
	}
	k.complete[t] = true
}

var nbtPath = reflect.TypeFor[nbt.Compound]().PkgPath()

func (k *known) sort() {
	k.complete = map[reflect.Type]bool{}
	k.list = map[reflect.Type][]reflect.Value{}
	for _, m := range []map[reflect.Type]map[string]reflect.Value{k.impl, k.values} {
		for t, vs := range m {
			names := make([]string, 0, len(vs))
			for n := range vs {
				names = append(names, n)
			}
			sort.Strings(names)
			for _, n := range names {
				k.list[t] = append(k.list[t], vs[n])
			}
		}
	}
}

var numbers = []int64{0, 1, 2, 3, 5, 100, 300, 70000, -1, -7, 1 << 40}

// fill gives every field a value. With all, optional ones too.
func (k *known) fill(v reflect.Value, r *rand.Rand, depth int, all bool) {
	switch v.Interface().(type) {
	case *nbt.Compound:
		v.Set(reflect.ValueOf(nbt.NewCompound().SetInt("a", numbers[r.Intn(4)]).SetString("b", "text")))
		return
	case *types.CacheableNbt:
		v.Set(reflect.ValueOf(types.NewCacheableNbt(nbt.NewCompound().SetInt("a", numbers[r.Intn(4)]))))
		return
	case *types.ItemStackExtraData:
		d := &types.ItemStackExtraData{CanPlaceOn: []string{"stone"}}
		if r.Intn(2) == 0 {
			d.Nbt = nbt.NewCompound().SetInt("a", 1)
		}
		v.Set(reflect.ValueOf(d))
		return
	case *types.BitSet:
		b := types.NewBitSet(65)
		b.Set(int64(r.Intn(65)), true)
		v.Set(reflect.ValueOf(b))
		return
	}
	if v.Kind() == reflect.Interface && v.NumMethod() > 0 && v.Type().PkgPath() != nbtPath {
		if !k.complete[v.Type()] {
			k.implementers(v.Type())
		}
	}
	if l := k.list[v.Type()]; len(l) > 0 {
		x := l[r.Intn(len(l))]
		if x.Kind() != reflect.Pointer || x.IsNil() {
			v.Set(x)
			return
		}
		n := reflect.New(x.Type().Elem())
		n.Elem().Set(x.Elem()) // what can't be reached from here stays as it was read
		k.fill(n.Elem(), r, depth+1, all)
		v.Set(n)
		return
	}
	switch v.Kind() {
	case reflect.Pointer:
		if depth < 10 && (all || r.Intn(2) == 0) {
			n := reflect.New(v.Type().Elem())
			k.fill(n.Elem(), r, depth+1, all)
			v.Set(n)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Field(i).CanSet() {
				k.fill(v.Field(i), r, depth+1, all)
			}
		}
	case reflect.Array:
		for i := range v.Len() {
			k.fill(v.Index(i), r, depth+1, all)
		}
	case reflect.Slice:
		if depth < 10 {
			n := reflect.MakeSlice(v.Type(), r.Intn(3), 3)
			for i := range n.Len() {
				k.fill(n.Index(i), r, depth+1, all)
			}
			v.Set(n)
		}
	case reflect.Map:
		m := reflect.MakeMap(v.Type())
		for range r.Intn(2) { // one at most: the order of more is up to chance
			key, val := reflect.New(v.Type().Key()).Elem(), reflect.New(v.Type().Elem()).Elem()
			k.fill(key, r, depth+1, all)
			k.fill(val, r, depth+1, all)
			m.SetMapIndex(key, val)
		}
		v.Set(m)
	case reflect.Int64:
		v.SetInt(numbers[r.Intn(len(numbers))])
	case reflect.Uint8:
		v.SetUint(uint64(r.Intn(256)))
	case reflect.Float64:
		v.SetFloat(float64(r.Intn(4000)-2000) / 4)
	case reflect.Bool:
		v.SetBool(r.Intn(2) == 0)
	case reflect.String:
		v.SetString([]string{"", "a", "some text", "minecraft:stone"}[r.Intn(4)])
	}
}
