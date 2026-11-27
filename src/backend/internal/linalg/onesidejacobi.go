package linalg

import (
	"math"
	"sort"

	"github.com/aniceswan/internal/helper"
)

func OneSideJacobi(m *helper.Matrix, tol float64, maxSweeps int) (*helper.Matrix, []float64) {
	mtx := m.Clone()

	normsSq := make([]float64, mtx.Cols)
	for j := 0; j < mtx.Cols; j++ {
		colJ, _ := mtx.Col(j)
		normsSq[j], _ = helper.Dot(colJ, colJ)
	}

	for sweeps := 1; sweeps <= maxSweeps; sweeps++ {
		converged := true

		for p := 0; p <= mtx.Cols-2; p++ {
			for q := p + 1; q <= mtx.Cols-1; q++ {
				alpha := normsSq[p]
				beta := normsSq[q]

				if alpha < 1e-24 || beta < 1e-24 {
					continue
				}

				colP, _ := mtx.Col(p)
				colQ, _ := mtx.Col(q)
				gamma, _ := helper.Dot(colP, colQ)

				if math.Abs(gamma) > tol*math.Sqrt(alpha*beta) {
					converged = false

					zeta := (beta - alpha) / (2 * gamma)
					var t float64
					if zeta >= 0 {
						t = 1.0 / (zeta + math.Hypot(1, zeta))
					} else {
						t = -1.0 / (-zeta + math.Hypot(1, zeta))
					}

					c := 1.0 / math.Hypot(1, t)
					s := c * t

					for r := 0; r < mtx.Rows; r++ {
						vp := colP[r]
						vq := colQ[r]
						colP[r] = c*vp - s*vq
						colQ[r] = s*vp + c*vq
					}

					normsSq[p], _ = helper.Dot(colP, colP)
					normsSq[q], _ = helper.Dot(colQ, colQ)
				}
			}
		}

		if converged {
			break
		}
	}

	sigma := make([]float64, mtx.Cols)
	for j := 0; j < mtx.Cols; j++ {
		colJ, _ := mtx.Col(j)
		sigma[j] = helper.Norm2(colJ)
		if sigma[j] >= 1e-12 {
			for r := 0; r < mtx.Rows; r++ {
				colJ[r] /= sigma[j]
			}
		} else {
			for r := 0; r < mtx.Rows; r++ {
				colJ[r] = 0
			}
		}
	}

	type eigenPair struct {
		oldCol int
		val    float64
	}
	pairs := make([]eigenPair, mtx.Cols)
	for i := 0; i < mtx.Cols; i++ {
		pairs[i] = eigenPair{oldCol: i, val: sigma[i]}
	}

	sort.SliceStable(pairs, func(i, j int) bool {
		return pairs[i].val > pairs[j].val
	})

	U := helper.New(mtx.Rows, mtx.Cols)
	sortedSigma := make([]float64, mtx.Cols)
	for newCol, pair := range pairs {
		sortedSigma[newCol] = pair.val
		nVal, _ := mtx.Col(pair.oldCol)
		_ = U.SetCol(newCol, nVal)
	}

	return U, sortedSigma
}
