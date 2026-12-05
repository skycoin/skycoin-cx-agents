// Command imagebench-cx.tools draws the test images of the image task set
// in imagebench-cx: shapes to count and describe, text to read and two
// images to compare. They are drawn here, so no image comes from elsewhere,
// and the same code always draws the same pixels.
//
//	go run ./imagebench-cx.tools [-dir imagebench-cx]
//
// Each image is written as TASK.spiffs+images+NAME.png for every task that
// uses it, so the task's starting files hold it at /spiffs/images/NAME.png.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// The colors of every image, a small palette so the files stay small.
var (
	colorWhite  = color.RGBA{255, 255, 255, 255}
	colorBlack  = color.RGBA{0, 0, 0, 255}
	colorRed    = color.RGBA{220, 30, 30, 255}
	colorBlue   = color.RGBA{30, 60, 220, 255}
	colorGreen  = color.RGBA{20, 160, 40, 255}
	colorYellow = color.RGBA{250, 210, 0, 255}
)

var palette = color.Palette{colorWhite, colorBlack, colorRed, colorBlue, colorGreen, colorYellow}

// imageUse is one image and the tasks whose starting files hold it.
type imageUse struct {
	imageName string
	draw      func() *image.Paletted
	tasks     []string
}

var imageUses = []imageUse{
	{"shapes.png", shapesDraw, []string{"image-caption-shapes"}},
	{"squares.png", squaresDraw, []string{"image-count-squares"}},
	{"label.png", labelDraw, []string{"image-read-text-label"}},
	{"stripes.png", stripesDraw, []string{"image-describe-stripes"}},
	{"first.png", compareFirstDraw, []string{"image-compare-two"}},
	{"second.png", compareSecondDraw, []string{"image-compare-two"}},
}

func canvasMake(width, height int) *image.Paletted {
	canvas := image.NewPaletted(image.Rect(0, 0, width, height), palette)
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(colorWhite), image.Point{}, draw.Src)
	return canvas
}

func rectangleFill(canvas *image.Paletted, x, y, width, height int, c color.Color) {
	draw.Draw(canvas, image.Rect(x, y, x+width, y+height), image.NewUniform(c), image.Point{}, draw.Src)
}

func circleFill(canvas *image.Paletted, centerX, centerY, radius int, c color.Color) {
	for y := -radius; y <= radius; y++ {
		for x := -radius; x <= radius; x++ {
			if x*x+y*y <= radius*radius {
				canvas.Set(centerX+x, centerY+y, c)
			}
		}
	}
}

// triangleFill fills a triangle pointing up, its base at baseY.
func triangleFill(canvas *image.Paletted, centerX, baseY, height int, c color.Color) {
	for row := 0; row < height; row++ {
		half := row * 3 / 4
		for x := centerX - half; x <= centerX+half; x++ {
			canvas.Set(x, baseY-height+row, c)
		}
	}
}

// shapesDraw is three red circles and two blue squares, for a caption.
func shapesDraw() *image.Paletted {
	canvas := canvasMake(192, 128)
	for _, x := range []int{36, 96, 156} {
		circleFill(canvas, x, 40, 20, colorRed)
	}
	rectangleFill(canvas, 46, 80, 36, 36, colorBlue)
	rectangleFill(canvas, 110, 80, 36, 36, colorBlue)
	return canvas
}

// squaresDraw is seven blue squares apart from each other, to count.
func squaresDraw() *image.Paletted {
	canvas := canvasMake(192, 128)
	for _, at := range [][2]int{{10, 12}, {70, 8}, {138, 18}, {28, 72}, {88, 64}, {150, 84}, {112, 104}} {
		rectangleFill(canvas, at[0], at[1], 20, 20, colorBlue)
	}
	return canvas
}

// labelText is the text label.png shows, the answer of its task.
const labelText = "CX-7319"

// labelDraw is labelText in black, drawn with the 7x13 bitmap font and
// scaled up four times so a model reads it easily.
func labelDraw() *image.Paletted {
	const scale = 4
	small := canvasMake(len(labelText)*7+4, 17)
	writer := font.Drawer{Dst: small, Src: image.NewUniform(colorBlack), Face: basicfont.Face7x13, Dot: fixed.P(2, 13)}
	writer.DrawString(labelText)
	canvas := canvasMake(small.Bounds().Dx()*scale, small.Bounds().Dy()*scale)
	for y := 0; y < canvas.Bounds().Dy(); y++ {
		for x := 0; x < canvas.Bounds().Dx(); x++ {
			canvas.SetColorIndex(x, y, small.ColorIndexAt(x/scale, y/scale))
		}
	}
	return canvas
}

// stripesDraw is three horizontal stripes, black, red and yellow from the
// top, to describe.
func stripesDraw() *image.Paletted {
	canvas := canvasMake(180, 108)
	rectangleFill(canvas, 0, 0, 180, 36, colorBlack)
	rectangleFill(canvas, 0, 36, 180, 36, colorRed)
	rectangleFill(canvas, 0, 72, 180, 36, colorYellow)
	return canvas
}

// compareFirstDraw is a red circle and a blue square.
func compareFirstDraw() *image.Paletted {
	canvas := canvasMake(208, 96)
	circleFill(canvas, 40, 48, 24, colorRed)
	rectangleFill(canvas, 80, 24, 48, 48, colorBlue)
	return canvas
}

// compareSecondDraw is the first image with a green triangle added.
func compareSecondDraw() *image.Paletted {
	canvas := compareFirstDraw()
	triangleFill(canvas, 172, 72, 44, colorGreen)
	return canvas
}

// imageEncode is the PNG of an image at the best compression.
func imageEncode(picture *image.Paletted) ([]byte, error) {
	var b bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestCompression}
	err := encoder.Encode(&b, picture)
	return b.Bytes(), err
}

// imageFileName is the starting file of task that holds image name.
func imageFileName(dir, task, imageName string) string {
	return filepath.Join(dir, task+".spiffs+images+"+imageName)
}

func main() {
	dir := flag.String("dir", "imagebench-cx", "folder of the image task set")
	flag.Parse()
	for _, use := range imageUses {
		imageBytes, err := imageEncode(use.draw())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, task := range use.tasks {
			if err := os.WriteFile(imageFileName(*dir, task, use.imageName), imageBytes, 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		}
	}
}
