package snowmanart

import (
	"bytes"
	"image/jpeg"
	"testing"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

func TestEveryOptionHasAPicture(t *testing.T) {
	loadOnce.Do(load)
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	for _, part := range core.SnowmanParts {
		for _, option := range core.SnowmanOptions(part) {
			if option.ID == core.SnowmanNone { // A bare part has no picture.
				continue
			}
			if len(layers(part, option.ID, false))+len(layers(part, option.ID, true)) == 0 {
				t.Errorf("no picture for %s %s", part, option.ID)
			}
		}
	}
}

func TestRenderStacksAllParts(t *testing.T) {
	data, err := Render(core.DefaultSnowman())
	if err != nil {
		t.Fatal(err)
	}
	picture, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if got := picture.Bounds().Size(); got.X != 1000 || got.Y != 1000 {
		t.Fatalf("size = %v, want 1000x1000", got)
	}
	other, err := Render(core.DefaultSnowman().With(core.SnowmanHat, "santa"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(data, other) {
		t.Fatal("a hat did not change the picture")
	}
}

func TestPicturesWithFrontInTheirNameAreDrawnInFrontOfTheBody(t *testing.T) {
	loadOnce.Do(load)
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	for option, want := range map[string]int{"hands": 1, "branches": 1, "hooves": 1, "wings": 1, "fairy": 1} {
		if back, front := layers(core.SnowmanArms, option, false), layers(core.SnowmanArms, option, true); len(back) != 0 || len(front) != want {
			t.Errorf("%s: %d behind the body and %d in front, want 0 and %d", option, len(back), len(front), want)
		}
	}
	if back, front := layers(core.SnowmanGround, "snow", false), layers(core.SnowmanGround, "snow", true); len(back) != 1 || len(front) != 0 {
		t.Errorf("snow: %d behind the body and %d in front, want 1 and 0", len(back), len(front))
	}
}

func TestPreviewIsSmallerAndSquare(t *testing.T) {
	snowman := core.DefaultSnowman().With(core.SnowmanHat, "santa")
	full, err := Render(snowman)
	if err != nil {
		t.Fatal(err)
	}
	preview, err := RenderPreview(snowman)
	if err != nil {
		t.Fatal(err)
	}
	picture, err := jpeg.Decode(bytes.NewReader(preview))
	if err != nil {
		t.Fatal(err)
	}
	if got := picture.Bounds().Size(); got.X != PreviewSize || got.Y != PreviewSize {
		t.Errorf("preview size = %v, want %dx%d", got, PreviewSize, PreviewSize)
	}
	if len(preview)*2 > len(full) {
		t.Errorf("preview is %d bytes against %d for the full picture, want at most half", len(preview), len(full))
	}
	if err := Warm(); err != nil {
		t.Fatal(err)
	}
}
