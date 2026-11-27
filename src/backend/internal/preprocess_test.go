package internal

import (
	"image"
	"image/color"
	"math"
	"testing"
)

func TestPreprocessFlattensColumns(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 2, 3))
	for i, value := range []uint8{10, 40, 20, 50, 30, 60} {
		img.SetGray(i%2, i/2, color.Gray{Y: value})
	}

	got, err := Preprocess(img, 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	for i, value := range []float64{10, 20, 30, 40, 50, 60} {
		if math.Abs(got[i]-value/255) > 1e-9 {
			t.Fatalf("vektor[%d] = %v, ingin %v", i, got[i], value/255)
		}
	}
}
