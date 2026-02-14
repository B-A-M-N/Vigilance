package spatial

import (
	"vigilance/pkg/models"
)

// Normalize transforms coordinates from environment-specific systems 
// to the Vigilance Standard (Y-up, Right-Handed, Meters).
func Normalize(agentType string, v models.Vector3) models.Vector3 {
	switch agentType {
	case "Blender":
		// Blender: Z-up, Right-Handed
		// X -> X, Y -> -Z, Z -> Y
		return models.Vector3{
			X: v.X,
			Y: v.Z,
			Z: -v.Y,
		}
	case "Unity":
		// Unity: Y-up, Left-Handed
		// We flip Z to convert Left-Handed to Right-Handed
		return models.Vector3{
			X: v.X,
			Y: v.Y,
			Z: -v.Z,
		}
	default:
		// Default to identity (already normalized or unknown)
		return v
	}
}
