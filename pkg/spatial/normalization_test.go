package spatial

import (
	"testing"
	"vigilance/pkg/models"
)

func TestNormalize(t *testing.T) {
	// 1. Blender Test (Z-up -> Y-up)
	blenderCoord := models.Vector3{X: 1, Y: 2, Z: 3}
	normalizedBlender := Normalize("Blender", blenderCoord)
	
	// X should stay 1
	// Y should become Z (3)
	// Z should become -Y (-2)
	if normalizedBlender.X != 1 || normalizedBlender.Y != 3 || normalizedBlender.Z != -2 {
		t.Errorf("Blender normalization failed: got %+v", normalizedBlender)
	}

	// 2. Unity Test (LH -> RH)
	unityCoord := models.Vector3{X: 1, Y: 2, Z: 3}
	normalizedUnity := Normalize("Unity", unityCoord)
	
	// X should stay 1
	// Y should stay 2
	// Z should be flipped (-3)
	if normalizedUnity.X != 1 || normalizedUnity.Y != 2 || normalizedUnity.Z != -3 {
		t.Errorf("Unity normalization failed: got %+v", normalizedUnity)
	}
}
