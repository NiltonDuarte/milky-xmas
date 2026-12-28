// Package snowmanart draws a snowman by stacking the transparent pictures of its parts.
//
// Every picture is 800×1000 and already in its place, so stacking needs no positions. The sky is
// 1000×1000, wider than the snowman, so the finished picture is square and fills more of a Discord message. A part
// option can have several pictures, such as a left and a right arm: all files named
// <part>-<option>.png or <part>-<option>-<anything>.png belong to it. A file with "front" in the rest of
// its name is drawn in front of the body instead of behind it.
package snowmanart

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"path"
	"sort"
	"strings"
	"sync"

	"github.com/NiltonDuarte/milky-xmas/src/internal/core"
)

//go:embed art/*.png art/*.gif art/background.jpg
var artFiles embed.FS

// Name is the file name of a drawing, for a message attachment.
const Name = "snowman.jpg"

// backgroundFile is the starry sky behind every snowman, already cropped to the canvas.
const backgroundFile = "art/background.jpg"

// layer is one step of the stacking: the pictures of a part, or the ones of it drawn in front of the body.
type layer struct {
	part  core.SnowmanPart
	front bool
}

// layerOrder is the stacking order, from the back: the arms behind the body, the body, the arms that
// are drawn in front of it (their file names have "front" in them, such as hands), the ground in front
// of its base, then everything drawn on the body.
var layerOrder = []layer{
	{core.SnowmanArms, false}, {"body", false}, {core.SnowmanArms, true}, {core.SnowmanGround, false},
	{core.SnowmanButtons, false}, {core.SnowmanMouth, false}, {core.SnowmanEyes, false}, {core.SnowmanNose, false}, {core.SnowmanHat, false},
}

var (
	loadOnce sync.Once
	pictures map[string]image.Image // By file name without the extension.
	sky      image.Image
	loadErr  error
)

func load() {
	entries, err := artFiles.ReadDir("art")
	if err != nil {
		loadErr = err
		return
	}
	data, err := artFiles.ReadFile(backgroundFile)
	if err != nil {
		loadErr = err
		return
	}
	if sky, err = jpeg.Decode(bytes.NewReader(data)); err != nil {
		loadErr = fmt.Errorf("%s: %w", backgroundFile, err)
		return
	}
	pictures = make(map[string]image.Image, len(entries))
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".png") {
			continue
		}
		data, err := artFiles.ReadFile(path.Join("art", entry.Name()))
		if err != nil {
			loadErr = err
			return
		}
		picture, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			loadErr = fmt.Errorf("%s: %w", entry.Name(), err)
			return
		}
		name := strings.TrimSuffix(entry.Name(), ".png")
		if name != "body" { // The body's size places the snowman in the sky.
			picture = trim(picture)
		}
		pictures[name] = picture
	}
}

// trim copies the part of a picture that has something drawn, still in its place. Most of a layer is
// transparent and takes 3 MB decoded, and every layer stays in memory: whole, they do not leave
// enough of the 256 MB the bot has in production.
func trim(picture image.Image) image.Image {
	whole, ok := picture.(*image.NRGBA)
	if !ok {
		return picture
	}
	var drawn image.Rectangle
	bounds := whole.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		first, last := -1, -1
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if whole.Pix[whole.PixOffset(x, y)+3] != 0 {
				if first < 0 {
					first = x
				}
				last = x
			}
		}
		if first >= 0 {
			drawn = drawn.Union(image.Rect(first, y, last+1, y+1))
		}
	}
	small := image.NewNRGBA(drawn)
	for y := drawn.Min.Y; y < drawn.Max.Y; y++ {
		from := whole.PixOffset(drawn.Min.X, y)
		copy(small.Pix[small.PixOffset(drawn.Min.X, y):], whole.Pix[from:from+4*drawn.Dx()])
	}
	return small
}

// Preload reads the pictures now, so the first snowman a player draws does not wait for it.
func Preload() error {
	loadOnce.Do(load)
	return loadErr
}

// layers are the pictures of an option, in a fixed order.
func layers(part core.SnowmanPart, option string, front bool) []image.Image {
	prefix := string(part) + "-" + option
	var names []string
	for name := range pictures {
		if (name == prefix || strings.HasPrefix(name, prefix+"-")) && strings.Contains(strings.TrimPrefix(name, prefix), "front") == front {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	found := make([]image.Image, len(names))
	for i, name := range names {
		found[i] = pictures[name]
	}
	return found
}

// compose stacks the snowman's layers over the sky. An option without a picture yet is left out.
func compose(snowman core.Snowman) (*image.RGBA, error) {
	loadOnce.Do(load)
	if loadErr != nil {
		return nil, loadErr
	}
	body, ok := pictures["body"]
	if !ok {
		return nil, fmt.Errorf("snowman art: no body picture")
	}
	canvas := image.NewRGBA(sky.Bounds())
	draw.Draw(canvas, canvas.Bounds(), sky, sky.Bounds().Min, draw.Src)
	// The snowman stands in the middle of the sky.
	inset := image.Pt((sky.Bounds().Dx()-body.Bounds().Dx())/2, 0)
	for _, step := range layerOrder {
		var stack []image.Image
		if step.part == "body" {
			stack = []image.Image{body}
		} else {
			stack = layers(step.part, snowman.Choice(step.part), step.front)
		}
		for _, picture := range stack {
			draw.Draw(canvas, picture.Bounds().Add(inset), picture, picture.Bounds().Min, draw.Over)
		}
	}
	return canvas, nil
}

// Render draws the snowman as a JPEG: the sky behind it is a photograph, so a PNG would be four times
// bigger and slower to send to Discord.
func Render(snowman core.Snowman) ([]byte, error) {
	canvas, err := compose(snowman)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, canvas, &jpeg.Options{Quality: 90}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// PreviewSize is the side, in pixels, of the picture the builder shows while a player chooses.
const PreviewSize = 600

// RenderPreview draws the snowman small, as the builder shows it: about a third of the bytes of
// Render, so it reaches the player sooner after each choice. The saved and shared pictures use Render.
func RenderPreview(snowman core.Snowman) ([]byte, error) {
	canvas, err := compose(snowman)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, shrink(canvas, PreviewSize), &jpeg.Options{Quality: 80}); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// shrink scales the picture down to a square of the given side by averaging the pixels each new pixel covers.
func shrink(source *image.RGBA, side int) *image.RGBA {
	bounds := source.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, side, side))
	for y := 0; y < side; y++ {
		top, bottom := bounds.Min.Y+y*bounds.Dy()/side, bounds.Min.Y+(y+1)*bounds.Dy()/side
		for x := 0; x < side; x++ {
			left, right := bounds.Min.X+x*bounds.Dx()/side, bounds.Min.X+(x+1)*bounds.Dx()/side
			var red, green, blue, count int
			for row := top; row < bottom; row++ {
				at := source.PixOffset(left, row)
				for column := left; column < right; column++ {
					red += int(source.Pix[at])
					green += int(source.Pix[at+1])
					blue += int(source.Pix[at+2])
					count++
					at += 4
				}
			}
			at := out.PixOffset(x, y)
			out.Pix[at], out.Pix[at+1], out.Pix[at+2], out.Pix[at+3] = uint8(red/count), uint8(green/count), uint8(blue/count), 255
		}
	}
	return out
}

// Warm reads and decodes the pictures now, so the first player does not wait for it.
func Warm() error {
	_, err := compose(core.DefaultSnowman())
	return err
}

// The two pictures of the introduction a player sees the first time they build: Anna asking,
// and Anna leaving.
const (
	IntroAskName  = "build-a-snowman.gif"
	IntroAwayName = "okay-bye.gif"
)

// IntroAsk is the animated picture that asks "Do you wanna build a snowman?".
func IntroAsk() ([]byte, error) { return artFiles.ReadFile("art/intro-ask.gif") }

// IntroAway is the animated picture shown when the player sends Anna away.
func IntroAway() ([]byte, error) { return artFiles.ReadFile("art/intro-away.gif") }
