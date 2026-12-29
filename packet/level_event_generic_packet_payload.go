package packet

import (
	protocol "github.com/CoreLightMc/BedrockProtocol"
	"github.com/CoreLightMc/BedrockProtocol/internal/rt"
	"github.com/CoreLightMc/BedrockProtocol/nbt"
)

// The data of this packet is a compound without its first and last bytes: no type, no name.

func (p *LevelEventGenericPacket) DecodePayload(in *protocol.Reader, protocolId int64) {
	p.EventId = in.VarIntReadSignedInt()
	c, n, err := nbt.ReadCompound(append([]byte{nbt.TagCompound, 0}, in.Rest()...), nbt.Network)
	if err != nil {
		panic(rt.DecodeError(err.Error()))
	}
	in.Skip(n - 2)
	p.EventData = c
}

func (p *LevelEventGenericPacket) EncodePayload(out *protocol.Writer, protocolId int64) {
	out.VarIntWriteSignedInt(p.EventId)
	out.Append(func(b []byte) []byte { return append(b, nbt.Write(p.EventData, nbt.Network)[2:]...) })
}
