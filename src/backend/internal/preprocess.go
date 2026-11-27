package internal

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
)

func PreprocessReader(r io.Reader, width int, height int) ([]float64, error) {
	img, err := LoadImage(r)
	if err != nil {
		return nil, err
	}
	return Preprocess(img, width, height)
}

func LoadImage(r io.Reader) (image.Image, error) {
	img, format, err := image.Decode(r)
	if err != nil {
		return nil, fmt.Errorf("Gambar tidak dapat dibaca. %w", err)
	}
	if format != "png" && format != "jpeg" {
		return nil, fmt.Errorf("Format %s tidak didukung. Gunakan format png atau jpeg", format)
	}
	return img, nil
}

func Preprocess(img image.Image, width int, height int) ([]float64, error) {
	if width <= 0 || height <= 0 {
		return nil, fmt.Errorf("Panjang dan tinggi citra harus lebih besar dari 0")
	}
	gray, w, h := toGrayscale(img)
	if w == 0 || h == 0 {
		return nil, fmt.Errorf("Gambarnya kosong")
	}
	return resize(gray, w, h, width, height), nil
}

func toGrayscale(img image.Image) ([]float64, int, int) {
	b := img.Bounds()
	w := b.Dx()
	h := b.Dy()
	gray := make([]float64, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			red, green, blue, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
			temp := 0.299*float64(red) + 0.587*float64(green) + 0.114*float64(blue)
			gray[y*w+x] = temp / 65535.0
		}
	}
	return gray, w, h
}

func resize(gray []float64, w int, h int, newW int, newH int) []float64 {
	resized := make([]float64, newW*newH)
	var xRatio float64 = 0
	var yRatio float64 = 0
	if newW > 1 {
		xRatio = float64(w-1) / float64(newW-1)
	}
	if newH > 1 {
		yRatio = float64(h-1) / float64(newH-1)
	}
	for y := 0; y < newH; y++ {
		yTemp := yRatio * float64(y)
		y0 := clamp(int(math.Floor(yTemp)), 0, h-1)
		y1 := clamp(int(math.Ceil(yTemp)), 0, h-1)
		yWeight := yTemp - float64(y0)

		for x := 0; x < newW; x++ {
			xTemp := xRatio * float64(x)
			x0 := clamp(int(math.Floor(xTemp)), 0, w-1)
			x1 := clamp(int(math.Ceil(xTemp)), 0, w-1)
			xWeight := xTemp - float64(x0)

			a := gray[y0*w+x0]
			b := gray[y0*w+x1]
			c := gray[y1*w+x0]
			d := gray[y1*w+x1]

			resized[x*newH+y] = a*(1-xWeight)*(1-yWeight) + b*(xWeight)*(1-yWeight) + c*(1-xWeight)*(yWeight) + d*(xWeight)*(yWeight)
		}
	}
	return resized
}

func clamp(x, flr, ceil int) int {
	if x < flr {
		return flr
	} else if x > ceil {
		return ceil
	} else {
		return x
	}
}
