package types

import (
	"github.com/CoreLightMc/BedrockProtocol/internal/rt"
	"github.com/CoreLightMc/BedrockProtocol/nbt"
)

func CameraSetInstruction_ParseVec3(c *nbt.Compound, name string) *Vector3 {
	t := c.GetTag(name)
	if t == nil {
		return nil
	}
	l, _ := t.(*nbt.List)
	if l.Len() != 3 || l.Elem != nbt.TagFloat {
		panic(rt.DecodeError(name + " should be a list of 3 floats"))
	}
	return &Vector3{float64(l.Values[0].(nbt.Float)), float64(l.Values[1].(nbt.Float)), float64(l.Values[2].(nbt.Float))}
}
