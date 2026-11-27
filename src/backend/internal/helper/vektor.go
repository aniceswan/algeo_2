package helper

import (
	"fmt"
	"math"
)

func (m *Matrix) SetCol(col int, vals []float64) error {
	if col < 0 || col >= m.Cols {
		return fmt.Errorf("indeks kolom %d di luar batas matriks (0..%d)", col, m.Cols-1)
	}
	if len(vals) != m.Rows {
		return fmt.Errorf("panjang vektor (%d) tidak sama dengan jumlah baris matriks (%d)", len(vals), m.Rows)
	}

	start := col * m.Rows
	copy(m.Data[start:start+m.Rows], vals)
	return nil
}

func (m *Matrix) Clone() *Matrix {
	res := New(m.Rows, m.Cols)
	copy(res.Data, m.Data)
	return res
}

func (m *Matrix) SliceCols(startCol, endCol int) (*Matrix, error) {
	if startCol < 0 || endCol > m.Cols || startCol >= endCol {
		return nil, fmt.Errorf("rentang kolom (%d..%d) tidak valid untuk matriks dengan %d kolom", startCol, endCol, m.Cols)
	}

	numCols := endCol - startCol
	res := New(m.Rows, numCols)
	copy(res.Data, m.Data[startCol*m.Rows:endCol*m.Rows])
	return res, nil
}

func EuclideanDistance(v1, v2 []float64) (float64, error) {
	if len(v1) != len(v2) {
		return 0, fmt.Errorf("panjang vektor tidak sama (%d vs %d)", len(v1), len(v2))
	}

	var sumSq float64
	for i := range v1 {
		diff := v1[i] - v2[i]
		sumSq += diff * diff
	}

	return math.Sqrt(sumSq), nil
}
