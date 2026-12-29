package types

import (
	"github.com/CoreLightMc/BedrockProtocol/internal/rt"
)

// ToJsonString returns the name of the piece in the login of older clients.
func (p PersonaSkinPieceType) ToJsonString() string {
	for k, v := range PersonaSkinPieceType_JSON_STRING_TO_CASE {
		if v == p {
			return k
		}
	}
	panic(rt.DecodeError("no JSON name for persona piece " + string(p)))
}
