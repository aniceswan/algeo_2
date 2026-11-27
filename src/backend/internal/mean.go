package internal

import (
	"fmt"

	"github.com/aniceswan/internal/helper"
)

func MeanFace(A *helper.Matrix) ([]float64, error) {
	if A == nil || A.Rows == 0 || A.Cols == 0 {
		return nil, fmt.Errorf("Matriks data kosong")
	}
	mean := make([]float64, A.Rows)
	for i := 0; i < A.Rows; i++ {
		for j := 0; j < A.Cols; j++ {
			mean[i] += A.At(i, j)
		}
		mean[i] /= float64(A.Cols)
	}
	return mean, nil
}

func CenteredMatrix(A *helper.Matrix, mean []float64) (*helper.Matrix, error) {
	if A == nil || A.Rows == 0 || A.Cols == 0 {
		return nil, fmt.Errorf("Matriks data kosong")
	}
	if A.Rows != len(mean) {
		return nil, fmt.Errorf("Jumlah baris matriks tidak sesuai dengan panjang mean face")
	}
	C := A.Clone()
	for i := 0; i < C.Rows; i++ {
		for j := 0; j < C.Cols; j++ {
			C.Set(i, j, C.At(i, j)-mean[i])
		}
	}
	return C, nil
}

func CenteredVector(x []float64, mean []float64) ([]float64, error) {
	if len(x) != len(mean) {
		return nil, fmt.Errorf("Panjang vektor tidak sama dengan panjang mean face")
	}
	out := make([]float64, len(x))
	for i := range x {
		out[i] = x[i] - mean[i]
	}
	return out, nil
}
