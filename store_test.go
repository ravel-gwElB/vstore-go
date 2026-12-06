package main

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func almostEqual(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestParseVector(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    int
		wantErr bool
	}{
		{"simple", "[1,2,3]", 3, false},
		{"empty", "[]", 0, true},
		{"bad json", "[1,", 0, true},
		{"not an array", "{\"a\":1}", 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vec, err := ParseVector([]byte(tt.in))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error for %q", tt.in)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(vec) != tt.want {
				t.Fatalf("got %d components, want %d", len(vec), tt.want)
			}
		})
	}
}

func TestCosine(t *testing.T) {
	tests := []struct {
		name    string
		a, b    []float64
		want    float64
		wantErr error
	}{
		{"orthogonal", []float64{1, 0}, []float64{0, 1}, 0, nil},
		{"identical", []float64{1, 2, 3}, []float64{1, 2, 3}, 1, nil},
		{"opposite", []float64{1, 0}, []float64{-1, 0}, -1, nil},
		{"mismatch", []float64{1}, []float64{1, 2}, 0, ErrDimensionMismatch},
		{"zero", []float64{0, 0}, []float64{1, 1}, 0, ErrZeroVector},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Cosine(tt.a, tt.b)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got error %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil && !almostEqual(got, tt.want) {
				t.Fatalf("got %.6f, want %.6f", got, tt.want)
			}
		})
	}
}

func TestPutEnforcesDimension(t *testing.T) {
	s := NewStore("unused.json")
	if err := s.Put("a", []float64{1, 0}); err != nil {
		t.Fatalf("first put: %v", err)
	}
	if err := s.Put("b", []float64{1, 0, 0}); !errors.Is(err, ErrDimensionMismatch) {
		t.Fatalf("got %v, want dimension mismatch", err)
	}
	if err := s.Put("", []float64{1}); err == nil {
		t.Fatal("expected an error for an empty id")
	}
	if _, err := s.Get("missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("got %v, want not found", err)
	}
}

func TestSearchRanking(t *testing.T) {
	s := NewStore("unused.json")
	must := func(id string, v []float64) {
		t.Helper()
		if err := s.Put(id, v); err != nil {
			t.Fatalf("put %s: %v", id, err)
		}
	}
	must("x", []float64{1, 0})
	must("y", []float64{0.9, 0.1})
	must("z", []float64{0, 1})
	hits, err := s.Search([]float64{1, 0}, 2)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(hits) != 2 {
		t.Fatalf("got %d hits, want 2", len(hits))
	}
	if hits[0].ID != "x" || hits[1].ID != "y" {
		t.Fatalf("unexpected order: %+v", hits)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "vectors.json")
	s := NewStore(path)
	if err := s.Put("alpha", []float64{0.5, 0.5}); err != nil {
		t.Fatalf("put: %v", err)
	}
	if err := s.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("stat: %v", err)
	}
	loaded := NewStore(path)
	if err := loaded.Load(); err != nil {
		t.Fatalf("load: %v", err)
	}
	vec, err := loaded.Get("alpha")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(vec) != 2 || !almostEqual(vec[0], 0.5) {
		t.Fatalf("unexpected vector: %v", vec)
	}
}
