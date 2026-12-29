package types

import (
	protocol "github.com/CoreLightMc/BedrockProtocol"
)

// Write writes the text for the newest version.
func (p *PrimitiveShapeTextPayload) Write(out *protocol.Writer) {
	p.WriteFor(out, protocol.CURRENT_PROTOCOL)
}
