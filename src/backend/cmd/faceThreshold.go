package main

const defaultFaceComponents = 75

// Thresholds were selected on the validation and ORL calibration splits.
var thresholdByK = [...]struct {
	k         int
	threshold float64
}{
	{1, 0.1}, {5, 1.6}, {10, 2.9}, {15, 4.1}, {19, 4.2}, {25, 4.4}, {35, 4.9},
	{50, 5.6}, {75, 6.1}, {100, 6.4}, {200, 7.5}, {400, 7.7}, {549, 8.2},
}

func (cfg Config) thresholdForK(k int) float64 {
	if cfg.FaceThreshold > 0 {
		return cfg.FaceThreshold
	}

	previous := thresholdByK[0]
	for _, next := range thresholdByK[1:] {
		if k <= next.k {
			fraction := float64(k-previous.k) / float64(next.k-previous.k)
			return previous.threshold + fraction*(next.threshold-previous.threshold)
		}
		previous = next
	}
	return previous.threshold
}
