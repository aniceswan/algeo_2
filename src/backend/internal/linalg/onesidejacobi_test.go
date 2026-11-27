package linalg

import (
	"fmt"
	"math"
	"testing"

	"github.com/aniceswan/internal/helper"
)

func TestOneSideJacobi(t *testing.T) {
	A := helper.New(3, 2)
	_ = A.SetCol(0, []float64{3, 0, 4})
	_ = A.SetCol(1, []float64{1, 2, 0})

	U, sigma := OneSideJacobi(A, 1e-12, 30)

	fmt.Println("Sigma:", sigma)

	if sigma[0] < sigma[1] {
		t.Errorf("sigma tidak terurut descending: %v", sigma)
	}

	u0, _ := U.Col(0)
	u1, _ := U.Col(1)
	if math.Abs(helper.Norm2(u0)-1.0) > 1e-9 || math.Abs(helper.Norm2(u1)-1.0) > 1e-9 {
		t.Errorf("kolom U tidak ternormalisasi: norm0=%f, norm1=%f", helper.Norm2(u0), helper.Norm2(u1))
	}

	dot, _ := helper.Dot(u0, u1)
	if math.Abs(dot) > 1e-9 {
		t.Errorf("kolom U tidak ortogonal: dot=%e", dot)
	}
}
