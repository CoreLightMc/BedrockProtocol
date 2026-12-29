package protocol

import (
	"fmt"
	"slices"
)

// Supported tells whether players with a protocol number can join.
func Supported(protocolId int64) bool { return slices.Contains(ACCEPTED_PROTOCOL, protocolId) }

// Format returns the number to read and write packets with, for a client that sent protocolId and gameVersion when it
// logged in. The two are the same for all versions but one: 1.26.44 changed the packets of 1.26.40 and kept the number.
func Format(protocolId int64, gameVersion string) int64 {
	var major, minor, patch int
	n, _ := fmt.Sscanf(gameVersion, "%d.%d.%d", &major, &minor, &patch)
	if protocolId == PROTOCOL_1_26_44 && n == 3 && major == 1 && minor == 26 && patch < 44 {
		return PROTOCOL_1_26_40
	}
	return protocolId
}
