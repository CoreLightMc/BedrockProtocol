package types

import (
	protocol "github.com/CoreLightMc/BedrockProtocol"
)

// Write encodes a camera preset using the fields available to the selected protocol.
func (p *CameraPreset) Write(out *protocol.Writer, protocolId int64) {
	CommonTypes_PutString(out, p.Name)
	CommonTypes_PutString(out, p.Parent)
	CommonTypes_WriteOptional(out, p.XPosition, (*protocol.Writer).LEWriteFloat)
	CommonTypes_WriteOptional(out, p.YPosition, (*protocol.Writer).LEWriteFloat)
	CommonTypes_WriteOptional(out, p.ZPosition, (*protocol.Writer).LEWriteFloat)
	CommonTypes_WriteOptional(out, p.Pitch, (*protocol.Writer).LEWriteFloat)
	CommonTypes_WriteOptional(out, p.Yaw, (*protocol.Writer).LEWriteFloat)
	if protocolId >= protocol.PROTOCOL_1_21_20 {
		if protocolId >= protocol.PROTOCOL_1_21_30 {
			CommonTypes_WriteOptional(out, p.RotationSpeed, (*protocol.Writer).LEWriteFloat)
			CommonTypes_WriteOptional(out, p.SnapToTarget, CommonTypes_PutBool)
			if protocolId >= protocol.PROTOCOL_1_21_40 {
				CommonTypes_WriteOptional(out, p.HorizontalRotationLimit, CommonTypes_PutVector2)
				CommonTypes_WriteOptional(out, p.VerticalRotationLimit, CommonTypes_PutVector2)
				CommonTypes_WriteOptional(out, p.ContinueTargeting, CommonTypes_PutBool)
				if protocolId >= protocol.PROTOCOL_1_21_50 {
					CommonTypes_WriteOptional(out, p.BlockListeningRadius, (*protocol.Writer).LEWriteFloat)
				}
			}
		}
		CommonTypes_WriteOptional(out, p.ViewOffset, CommonTypes_PutVector2)
		if protocolId >= protocol.PROTOCOL_1_21_30 {
			CommonTypes_WriteOptional(out, p.EntityOffset, CommonTypes_PutVector3)
		}
		CommonTypes_WriteOptional(out, p.Radius, (*protocol.Writer).LEWriteFloat)
		if protocolId >= protocol.PROTOCOL_1_21_60 {
			CommonTypes_WriteOptional(out, p.YawLimitMin, (*protocol.Writer).LEWriteFloat)
			CommonTypes_WriteOptional(out, p.YawLimitMax, (*protocol.Writer).LEWriteFloat)
		}
	}
	CommonTypes_WriteOptional(out, p.AudioListenerType, (*protocol.Writer).ByteWriteUnsigned)
	CommonTypes_WriteOptional(out, p.PlayerEffects, CommonTypes_PutBool)
	if protocolId >= protocol.PROTOCOL_1_21_40 {
		if protocolId <= protocol.PROTOCOL_1_21_80 {
			CommonTypes_WriteOptional(out, p.AlignTargetAndCameraForward, CommonTypes_PutBool)
		}
		if protocolId >= protocol.PROTOCOL_1_21_50 {
			if protocolId >= protocol.PROTOCOL_1_21_60 {
				CommonTypes_WriteOptionalRef(out, p.AimAssist, func(out *protocol.Writer, v *CameraPresetAimAssist) { v.Write(out) })
				if protocolId >= protocol.PROTOCOL_1_21_80 {
					CommonTypes_WriteOptional(out, p.ControlScheme, func(out *protocol.Writer, v ControlScheme) { out.ByteWriteUnsigned(int64(v)) })
				}
			} else {
				// Protocol 766 carries an optional boolean, not the full aim-assist structure.
				CommonTypes_WriteOptionalRef(out, p.AimAssist, func(out *protocol.Writer, _ *CameraPresetAimAssist) { CommonTypes_PutBool(out, true) })
			}
		}
	}
	if protocolId >= protocol.PROTOCOL_1_26_50 {
		CommonTypes_PutBool(out, p.ApplyInheritedStartingRotation)
		CommonTypes_WriteOptional(out, p.StartingRotation, CommonTypes_PutVector2)
	}
}
