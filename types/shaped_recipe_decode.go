package types

import (
	"fmt"

	protocol "github.com/CoreLightMc/BedrockProtocol"
	"github.com/CoreLightMc/BedrockProtocol/internal/rt"
	"github.com/google/uuid"
)

func ShapedRecipe_Decode(in *protocol.Reader, protocolId int64) *ShapedRecipe {
	id := CommonTypes_GetString(in)
	width, height := in.VarIntReadSignedInt(), in.VarIntReadSignedInt()
	if width < 1 || width > 3 || height < 1 || height > 3 {
		panic(rt.DecodeError(fmt.Sprintf("bad recipe size %dx%d", width, height)))
	}
	if protocolId >= protocol.PROTOCOL_1_26_40 {
		if n := in.VarIntReadUnsignedInt(); n != width*height {
			panic(rt.DecodeError(fmt.Sprintf("%d ingredients in a recipe of %dx%d", n, width, height)))
		}
	}
	input := make([][]*RecipeIngredient, height)
	for y := range input {
		for x := int64(0); x < width; x++ {
			input[y] = append(input[y], CommonTypes_GetRecipeIngredient(in, protocolId))
		}
	}
	output := CommonTypes_ReadList(in, func(in *protocol.Reader) *ItemStack { return CommonTypes_GetItemStackWithoutStackId(in, protocolId) }, -1)
	var u uuid.UUID = CommonTypes_GetUUID(in)
	block, priority, symmetric := CommonTypes_GetString(in), in.VarIntReadSignedInt(), true
	var unlock *RecipeUnlockingRequirement
	if protocolId >= protocol.PROTOCOL_1_20_80 {
		symmetric = CommonTypes_GetBool(in)
		if protocolId >= protocol.PROTOCOL_1_26_40 {
			unlock = CommonTypes_ReadOptionalRef(in, func(in *protocol.Reader) *RecipeUnlockingRequirement {
				return RecipeUnlockingRequirement_Read(in, protocolId)
			})
		} else if protocolId >= protocol.PROTOCOL_1_21_0 {
			unlock = RecipeUnlockingRequirement_Read(in, protocolId)
		}
	}
	return NewShapedRecipe(id, input, output, u, block, priority, symmetric, unlock, CommonTypes_ReadRecipeNetId(in))
}
