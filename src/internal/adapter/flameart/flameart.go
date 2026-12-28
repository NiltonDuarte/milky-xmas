// Package flameart draws the demon's festival by stacking transparent pictures.
//
// Every picture is 1000×1000 and already in its place, like the snowman's, so stacking needs no
// positions. The scene is a living room with a fireplace and a sofa, and the flame's stage chooses
// the layers: out, low, steady, roaring and full. A layer is <name>.png in art/.
//
// The first pictures were drawn by a program as placeholders so the picture could be tried in
// Discord; the developer's drawings replace them file by file, with the same names.
package flameart

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"path"
	"sync"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

//go:embed art/*.png
var artFiles embed.FS

// Name is the file name of the picture, for a message attachment.
const Name = "festival.png"

// stageLayers are the layers of each stage, from the back. The room is the first of every stage, and the
// wrought-iron screen is drawn over the fire, which burns behind it.
var stageLayers = map[core.FlameStage][]string{
	core.FlameOut:     {"room", "screen"},
	core.FlameLow:     {"room", "goat-sofa", "fire-low", "screen"},
	core.FlameSteady:  {"room", "decor", "goat-sofa", "goat-horns", "fire-steady", "screen"},
	core.FlameRoaring: {"room", "decor", "fire-roaring", "screen", "goat-burn-1", "monkey-light"},
	core.FlameFull:    {"room", "decor", "fire-full", "screen", "goat-burn-2", "monkey-dance", "sparks"},
}

var (
	mu       sync.Mutex
	pictures = make(map[core.FlameStage][]byte) // The finished picture of each stage, drawn once.
)

func layer(name string) (image.Image, error) {
	data, err := artFiles.ReadFile(path.Join("art", name+".png"))
	if err != nil {
		return nil, err
	}
	picture, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("%s.png: %w", name, err)
	}
	return picture, nil
}

// Render is the picture of a stage as a PNG. Each stage is drawn once and kept.
func Render(stage core.FlameStage) ([]byte, error) {
	mu.Lock()
	defer mu.Unlock()
	if data, ok := pictures[stage]; ok {
		return data, nil
	}
	names, ok := stageLayers[stage]
	if !ok {
		return nil, fmt.Errorf("flame art: no picture for stage %d", stage)
	}
	var canvas *image.NRGBA
	for _, name := range names {
		picture, err := layer(name)
		if err != nil {
			return nil, err
		}
		if canvas == nil {
			canvas = image.NewNRGBA(picture.Bounds())
		}
		draw.Draw(canvas, picture.Bounds(), picture, picture.Bounds().Min, draw.Over)
	}
	var out bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(&out, canvas); err != nil {
		return nil, err
	}
	pictures[stage] = out.Bytes()
	return pictures[stage], nil
}

// Warm draws every stage now, so the first player does not wait for it.
func Warm() error {
	for _, stage := range core.FlameStages {
		if _, err := Render(stage); err != nil {
			return err
		}
	}
	return nil
}
