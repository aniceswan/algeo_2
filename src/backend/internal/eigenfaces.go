package internal

import (
	"errors"
	"fmt"
	"math"

	"github.com/aniceswan/internal/helper"
	"github.com/aniceswan/internal/linalg"
)

type EigenfaceModel struct {
	MeanFace  []float64
	A         *helper.Matrix
	U         *helper.Matrix
	Uk        *helper.Matrix
	Sigma     []float64
	MaxK      int
	WTrain    [][]float64
	Labels    []string
	Paths     []string
	Width     int
	Height    int
	K         int
	Threshold float64
}

type RecognitionResult struct {
	Label       string
	MatchedPath string
	Distance    float64
	Threshold   float64
	Recognized  bool
}

func Train(ds *Dataset, width, height, k int, threshold float64) (*EigenfaceModel, error) {
	if ds == nil || ds.Data == nil || ds.Data.Cols == 0 {
		return nil, errors.New("dataset kosong")
	}
	if k <= 0 {
		return nil, fmt.Errorf("nilai k (%d) harus lebih besar dari 0", k)
	}

	meanFace, err := MeanFace(ds.Data)
	if err != nil {
		return nil, err
	}

	A, err := CenteredMatrix(ds.Data, meanFace)
	if err != nil {
		return nil, err
	}

	U, sigma := linalg.OneSideJacobi(A, 1e-12, 30)

	maxK := 0
	for _, s := range sigma {
		if s >= 1e-12 {
			maxK++
		}
	}
	if maxK == 0 {
		return nil, errors.New("gagal mengekstrak komponen utama: seluruh singular value bernilai nol")
	}
	if k > maxK {
		return nil, fmt.Errorf("nilai k (%d) melebihi batas komponen valid maksimal (%d)", k, maxK)
	}

	model := &EigenfaceModel{
		MeanFace:  meanFace,
		A:         A,
		U:         U,
		Sigma:     sigma,
		MaxK:      maxK,
		Labels:    ds.Labels,
		Paths:     ds.Paths,
		Width:     width,
		Height:    height,
		Threshold: threshold,
	}

	if err := model.UpdateK(k); err != nil {
		return nil, err
	}

	return model, nil
}

func (m *EigenfaceModel) UpdateK(newK int) error {
	if newK <= 0 || newK > m.MaxK {
		return fmt.Errorf("nilai k (%d) tidak valid, masukkan angka antara 1 sampai %d", newK, m.MaxK)
	}

	Uk, err := m.U.SliceCols(0, newK)
	if err != nil {
		return err
	}

	wTrain := make([][]float64, m.A.Cols)
	for i := 0; i < m.A.Cols; i++ {
		colA, err := m.A.Col(i)
		if err != nil {
			return err
		}
		w, err := ProjectFace(Uk, colA)
		if err != nil {
			return err
		}
		wTrain[i] = w
	}

	m.Uk = Uk
	m.WTrain = wTrain
	m.K = newK
	return nil
}

func ProjectFace(Uk *helper.Matrix, centered []float64) ([]float64, error) {
	weights := make([]float64, Uk.Cols)
	for j := 0; j < Uk.Cols; j++ {
		uCol, err := Uk.Col(j)
		if err != nil {
			return nil, err
		}
		w, err := helper.Dot(uCol, centered)
		if err != nil {
			return nil, err
		}
		weights[j] = w
	}
	return weights, nil
}

func (m *EigenfaceModel) Recognize(queryVec []float64) (*RecognitionResult, error) {
	centered, err := CenteredVector(queryVec, m.MeanFace)
	if err != nil {
		return nil, err
	}

	wQuery, err := ProjectFace(m.Uk, centered)
	if err != nil {
		return nil, err
	}

	minDist := math.Inf(1)
	bestIdx := -1

	for i, wTrain := range m.WTrain {
		dist, err := helper.EuclideanDistance(wQuery, wTrain)
		if err != nil {
			return nil, err
		}
		if dist < minDist {
			minDist = dist
			bestIdx = i
		}
	}

	if bestIdx == -1 || minDist > m.Threshold {
		return &RecognitionResult{
			Label:      "Unknown",
			Distance:   minDist,
			Threshold:  m.Threshold,
			Recognized: false,
		}, nil
	}

	return &RecognitionResult{
		Label:       m.Labels[bestIdx],
		MatchedPath: m.Paths[bestIdx],
		Distance:    minDist,
		Threshold:   m.Threshold,
		Recognized:  true,
	}, nil
}
