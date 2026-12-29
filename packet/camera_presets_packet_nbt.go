package packet

import (
	"github.com/CoreLightMc/BedrockProtocol/internal/rt"
	"github.com/CoreLightMc/BedrockProtocol/nbt"
	"github.com/CoreLightMc/BedrockProtocol/types"
)

func (p *CameraPresetsPacket) FromNBT(c *nbt.Compound) {
	p.Presets = nil
	l := c.GetListTag("presets")
	if l == nil {
		panic(rt.DecodeError("missing presets"))
	}
	for _, t := range l.Values {
		x, ok := t.(*nbt.Compound)
		if !ok {
			panic(rt.DecodeError("a preset is not a compound"))
		}
		p.Presets = append(p.Presets, types.CameraPreset_FromNBT(x))
	}
}
