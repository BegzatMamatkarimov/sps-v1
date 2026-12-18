// Package ml is a small, dependency-free toolkit for the risk model: feature standardisation, logistic
// regression trained by deterministic batch gradient descent, and the evaluation metrics. It has no
// database and no randomness of its own: every random choice takes an explicit seed.
package ml

import (
	"errors"
	"math"
)

// Standardizer rescales every feature to zero mean and unit variance. A constant feature gets Std 1, so it
// becomes 0 instead of NaN.
type Standardizer struct {
	Mean []float64 `json:"mean"`
	Std  []float64 `json:"std"`
}

// FitStandardizer computes the mean and the population standard deviation of every column.
func FitStandardizer(x [][]float64) (Standardizer, error) {
	if len(x) == 0 || len(x[0]) == 0 {
		return Standardizer{}, errors.New("ml: no data")
	}
	d := len(x[0])
	s := Standardizer{Mean: make([]float64, d), Std: make([]float64, d)}
	for _, row := range x {
		if len(row) != d {
			return Standardizer{}, errors.New("ml: ragged matrix")
		}
		for j, v := range row {
			s.Mean[j] += v
		}
	}
	n := float64(len(x))
	for j := range s.Mean {
		s.Mean[j] /= n
	}
	for _, row := range x {
		for j, v := range row {
			s.Std[j] += (v - s.Mean[j]) * (v - s.Mean[j])
		}
	}
	for j := range s.Std {
		s.Std[j] = math.Sqrt(s.Std[j] / n)
		if s.Std[j] < 1e-12 {
			s.Std[j] = 1
		}
	}
	return s, nil
}

// Transform returns the standardised copy of one row.
func (s Standardizer) Transform(row []float64) []float64 {
	out := make([]float64, len(row))
	for j, v := range row {
		out[j] = (v - s.Mean[j]) / s.Std[j]
	}
	return out
}

// TransformAll standardises every row.
func (s Standardizer) TransformAll(x [][]float64) [][]float64 {
	out := make([][]float64, len(x))
	for i, row := range x {
		out[i] = s.Transform(row)
	}
	return out
}

// Model is a logistic regression on standardised features.
type Model struct {
	Scaler  Standardizer `json:"scaler"`
	Weights []float64    `json:"weights"` // one per feature, in standardised units
	Bias    float64      `json:"bias"`
}

// Options are the hyperparameters of Train.
type Options struct {
	LearningRate float64 `json:"learningRate"`
	Epochs       int     `json:"epochs"`
	L2           float64 `json:"l2"` // strength of the ridge penalty (the bias is not penalised)
}

// Sigmoid is the logistic function, stable for large |z|.
func Sigmoid(z float64) float64 {
	if z >= 0 {
		return 1 / (1 + math.Exp(-z))
	}
	e := math.Exp(z)
	return e / (1 + e)
}

// Train fits the model by full-batch gradient descent on the mean log loss plus (L2/2)·|w|². The result
// depends only on the data and the options.
func Train(x [][]float64, y []int, opt Options) (Model, error) {
	if len(x) == 0 || len(x) != len(y) {
		return Model{}, errors.New("ml: x and y must be non-empty and of equal length")
	}
	if opt.LearningRate <= 0 || opt.Epochs <= 0 || opt.L2 < 0 {
		return Model{}, errors.New("ml: invalid options")
	}
	scaler, err := FitStandardizer(x)
	if err != nil {
		return Model{}, err
	}
	z := scaler.TransformAll(x)
	d := len(z[0])
	w := make([]float64, d)
	var b float64
	n := float64(len(z))
	grad := make([]float64, d)
	for epoch := 0; epoch < opt.Epochs; epoch++ {
		for j := range grad {
			grad[j] = 0
		}
		var gb float64
		for i, row := range z {
			e := Sigmoid(dot(w, row)+b) - float64(y[i])
			for j, v := range row {
				grad[j] += e * v
			}
			gb += e
		}
		for j := range w {
			w[j] -= opt.LearningRate * (grad[j]/n + opt.L2*w[j])
		}
		b -= opt.LearningRate * gb / n
	}
	return Model{Scaler: scaler, Weights: w, Bias: b}, nil
}

func dot(a, b []float64) float64 {
	var s float64
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}

// Predict returns the probability of the positive class for one raw (unscaled) feature row.
func (m Model) Predict(row []float64) float64 {
	return Sigmoid(dot(m.Weights, m.Scaler.Transform(row)) + m.Bias)
}

// PredictAll returns the probabilities of every row.
func (m Model) PredictAll(x [][]float64) []float64 {
	out := make([]float64, len(x))
	for i, row := range x {
		out[i] = m.Predict(row)
	}
	return out
}

// Contributions returns weight·standardised value of every feature for one row: the share each feature adds
// to the log-odds (the bias is separate). It explains a single prediction.
func (m Model) Contributions(row []float64) []float64 {
	z := m.Scaler.Transform(row)
	out := make([]float64, len(z))
	for j := range z {
		out[j] = m.Weights[j] * z[j]
	}
	return out
}
