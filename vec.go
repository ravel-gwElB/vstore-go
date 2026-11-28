package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
)

// ErrDimensionMismatch reports vectors whose lengths differ.
var ErrDimensionMismatch = errors.New("vector dimension mismatch")

// ErrZeroVector reports a vector of zero magnitude, whose angle is undefined.
var ErrZeroVector = errors.New("vector has zero magnitude")

// ParseVector decodes a JSON array of numbers into a float64 slice.
func ParseVector(data []byte) ([]float64, error) {
	var raw []float64
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("decode vector: %w", err)
	}
	if len(raw) == 0 {
		return nil, errors.New("vector is empty")
	}
	for i, v := range raw {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("component %d is not finite", i)
		}
	}
	return raw, nil
}

// Cosine returns the cosine similarity of a and b in the range [-1, 1].
func Cosine(a, b []float64) (float64, error) {
	if len(a) != len(b) {
		return 0, ErrDimensionMismatch
	}
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0, ErrZeroVector
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb)), nil
}
