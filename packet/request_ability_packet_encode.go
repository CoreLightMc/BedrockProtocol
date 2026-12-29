package packet

import (
	protocol "github.com/CoreLightMc/BedrockProtocol"
	"github.com/CoreLightMc/BedrockProtocol/types"
)

func (p *RequestAbilityPacket) EncodePayload(out *protocol.Writer, protocolId int64) {
	out.VarIntWriteSignedInt(p.AbilityId)
	b, isBool := p.AbilityValue.(bool)
	f, _ := p.AbilityValue.(float64)
	if isBool {
		out.ByteWriteUnsigned(RequestAbilityPacket_VALUE_TYPE_BOOL)
	} else {
		out.ByteWriteUnsigned(RequestAbilityPacket_VALUE_TYPE_FLOAT)
	}
	types.CommonTypes_PutBool(out, b)
	out.LEWriteFloat(f)
}
