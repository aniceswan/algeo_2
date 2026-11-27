package helper

import (
	"fmt"
	"math"
)

type Matrix struct {
	Rows, Cols int
	Data       []float64
}

func New(rows, cols int) *Matrix {
	return &Matrix{
		Rows: rows,
		Cols: cols,
		Data: make([]float64, rows*cols),
	}
}

func (m *Matrix) At(rows, cols int) float64 {
	if rows >= m.Rows || cols >= m.Cols || rows < 0 || cols < 0 {
		panic("rows/cols tidak sesuai")
	}
	return m.Data[cols*m.Rows+rows]
}

func (m *Matrix) Set(rows, cols int, val float64) {
	if rows >= m.Rows || cols >= m.Cols || rows < 0 || cols < 0 {
		panic("rows/cols tidak sesuai")
	}
	m.Data[cols*m.Rows+rows] = val
}

func (m *Matrix) Row(row int) ([]float64, error) {
	if row < 0 || row >= m.Rows {
		return nil, fmt.Errorf("nilai row melebihi ukuran row pada matrix")
	}

	res := make([]float64, m.Cols)
	for c := 0; c < m.Cols; c++ {
		res[c] = m.Data[c*m.Rows+row]
	}

	return res, nil
}

func (m *Matrix) Col(col int) ([]float64, error) {
	if col < 0 || col >= m.Cols {
		return nil, fmt.Errorf("nilai kolom melebihi ukuran kolom pada matrix")
	}

	return m.Data[col*m.Rows : (col+1)*m.Rows], nil
}

func (m *Matrix) Add(mtx *Matrix) (*Matrix, error) {
	if m.Cols != mtx.Cols || m.Rows != mtx.Rows {
		return nil, fmt.Errorf("Ukuran matriks tidak sama")
	}

	mtxRes := New(m.Rows, m.Cols)

	for i := 0; i < len(m.Data); i++ {
		mtxRes.Data[i] = m.Data[i] + mtx.Data[i]
	}

	return mtxRes, nil
}

func (m *Matrix) Sub(mtx *Matrix) (*Matrix, error) {
	if m.Cols != mtx.Cols || m.Rows != mtx.Rows {
		return nil, fmt.Errorf("Ukuran matriks tidak sama")
	}

	mtxRes := New(m.Rows, m.Cols)

	for i := 0; i < len(m.Data); i++ {
		mtxRes.Data[i] = m.Data[i] - mtx.Data[i]
	}

	return mtxRes, nil
}

func (m *Matrix) Mul(other *Matrix) (*Matrix, error) {
	if m.Cols != other.Rows {
		return nil, fmt.Errorf("ukuran kolom matriks 1 (%d) tidak sama dengan baris matriks 2 (%d)", m.Cols, other.Rows)
	}

	mtxRes := New(m.Rows, other.Cols)

	for r := 0; r < m.Rows; r++ {
		for c := 0; c < other.Cols; c++ {
			var sum float64
			for k := 0; k < m.Cols; k++ {
				sum += m.At(r, k) * other.At(k, c)
			}
			mtxRes.Set(r, c, sum)
		}
	}

	return mtxRes, nil
}

func (m *Matrix) Transpose() *Matrix {
	mtxRes := New(m.Cols, m.Rows)

	for r := 0; r < m.Rows; r++ {
		for c := 0; c < m.Cols; c++ {
			mtxRes.Set(c, r, m.At(r, c))
		}
	}
	return mtxRes
}

func Dot(v1, v2 []float64) (float64, error) {
	if len(v1) != len(v2) {
		return 0, fmt.Errorf("Jumlah baris pada vektor berbeda")
	}
	var dotRes float64

	for i := range v1 {
		dotRes += v1[i] * v2[i]
	}
	return dotRes, nil
}

func Norm2(v []float64) float64 {
	d, _ := Dot(v, v)
	return math.Sqrt(d)
}
