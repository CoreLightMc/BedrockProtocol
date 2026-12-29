package types

import (
	"github.com/CoreLightMc/BedrockProtocol/internal/rt"
)

func flip(ms ...map[int64]int64) map[int64]int64 {
	o := map[int64]int64{}
	for _, m := range ms {
		for k, v := range m {
			o[v] = k
		}
	}
	return o
}

var (
	legacyToAction = flip(ItemStackRequestActionType_LEGACY_ONLY_TYPES, ItemStackRequestActionType_PRE_1_26_60_INNER_TYPES)
	outerToAction  = flip(ItemStackRequestActionType_PRE_1_26_60_OUTER_TYPES)
)

func ItemStackRequestActionType_FromLegacyId(id int64) *int64 { return rt.MapGet(legacyToAction, id) }
func ItemStackRequestActionType_FromPre1_26_60OuterId(id int64) *int64 {
	return rt.MapGet(outerToAction, id)
}
