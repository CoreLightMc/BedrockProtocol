package types

import (
	"sync"

	protocol "github.com/CoreLightMc/BedrockProtocol"
	"github.com/CoreLightMc/BedrockProtocol/internal/rt"
	"github.com/CoreLightMc/BedrockProtocol/nbt"
)

// CacheableNbt is NBT that is encoded once and then sent many times.
type CacheableNbt struct {
	root nbt.Tag
	once sync.Once
	enc  string
}

// NewCacheableNbt wraps a tag, which must not be changed afterwards.
func NewCacheableNbt(t nbt.Tag) *CacheableNbt { return &CacheableNbt{root: t} }
func (c *CacheableNbt) GetRoot() nbt.Tag      { return c.root }
func (c *CacheableNbt) GetEncodedNbt() string {
	c.once.Do(func() { c.enc = string(nbt.Write(c.root, nbt.Network)) })
	return c.enc
}

func CommonTypes_GetNbtRoot(in *protocol.Reader) nbt.Tag {
	t, n, err := nbt.Read(in.Rest(), nbt.Network)
	if err != nil {
		panic(rt.DecodeError(err.Error()))
	}
	in.Skip(n)
	return t
}
func CommonTypes_GetNbtCompoundRoot(in *protocol.Reader) *nbt.Compound {
	c, ok := CommonTypes_GetNbtRoot(in).(*nbt.Compound)
	if !ok {
		panic(rt.DecodeError("the NBT root is not a compound"))
	}
	return c
}
