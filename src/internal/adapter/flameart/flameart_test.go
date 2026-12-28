package flameart

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestEveryStageHasItsLayersAndIsASquarePicture(t *testing.T) {
	for _, stage := range core.FlameStages {
		names, ok := stageLayers[stage]
		if !ok || len(names) == 0 || names[0] != "room" {
			t.Errorf("stage %d has layers %v, want the room first", stage, names)
		}
		for _, name := range names {
			if _, err := layer(name); err != nil {
				t.Errorf("stage %d: %v", stage, err)
			}
		}
		data, err := Render(stage)
		if err != nil {
			t.Fatalf("stage %d: %v", stage, err)
		}
		picture, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("stage %d: %v", stage, err)
		}
		if size := picture.Bounds().Size(); size.X != 1000 || size.Y != 1000 {
			t.Errorf("stage %d is %v, want 1000x1000", stage, size)
		}
	}
}

func TestTheFiveStagesLookDifferent(t *testing.T) {
	seen := map[string]core.FlameStage{}
	for _, stage := range core.FlameStages {
		data, err := Render(stage)
		if err != nil {
			t.Fatal(err)
		}
		if other, dup := seen[string(data)]; dup {
			t.Errorf("stages %d and %d have the same picture", other, stage)
		}
		seen[string(data)] = stage
	}
	if _, err := Render(core.FlameStage(99)); err == nil {
		t.Error("an unknown stage got a picture")
	}
}

func TestEveryLayerFileIsUsed(t *testing.T) {
	used := map[string]bool{}
	for _, names := range stageLayers {
		for _, name := range names {
			used[name+".png"] = true
		}
	}
	entries, err := artFiles.ReadDir("art")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !used[entry.Name()] {
			t.Errorf("art/%s is not used by any stage", entry.Name())
		}
	}
}

func TestPicturesStaySmallEnoughToSend(t *testing.T) {
	for _, stage := range core.FlameStages {
		data, _ := Render(stage)
		if len(data) > 1_500_000 {
			t.Errorf("stage %d is %d bytes", stage, len(data))
		}
	}
}
