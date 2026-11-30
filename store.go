package main

import (
	"encoding/json"
	"errors"
	"os"
	"sort"
)

// ErrNotFound reports a lookup for an id that is not stored.
var ErrNotFound = errors.New("id not found")

// Entry is a single stored vector with its identifier.
type Entry struct {
	ID     string    `json:"id"`
	Vector []float64 `json:"vector"`
}

// Store keeps vectors in memory and persists them as one JSON document.
type Store struct {
	path    string
	dim     int
	entries map[string][]float64
}

// NewStore returns an empty store backed by path.
func NewStore(path string) *Store {
	return &Store{path: path, entries: make(map[string][]float64)}
}

// Put inserts or replaces the vector under id, enforcing one dimension.
func (s *Store) Put(id string, vec []float64) error {
	if id == "" {
		return errors.New("id must not be empty")
	}
	if len(vec) == 0 {
		return errors.New("vector must not be empty")
	}
	if s.dim == 0 {
		s.dim = len(vec)
	} else if len(vec) != s.dim {
		return ErrDimensionMismatch
	}
	cp := make([]float64, len(vec))
	copy(cp, vec)
	s.entries[id] = cp
	return nil
}

// Get returns the vector stored under id.
func (s *Store) Get(id string) ([]float64, error) {
	vec, ok := s.entries[id]
	if !ok {
		return nil, ErrNotFound
	}
	return vec, nil
}

// IDs returns the stored identifiers in ascending order.
func (s *Store) IDs() []string {
	ids := make([]string, 0, len(s.entries))
	for id := range s.entries {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Hit is one ranked search result.
type Hit struct {
	ID    string  `json:"id"`
	Score float64 `json:"score"`
}

// Search ranks stored vectors against query and returns the top k hits.
func (s *Store) Search(query []float64, k int) ([]Hit, error) {
	if len(query) != s.dim {
		return nil, ErrDimensionMismatch
	}
	hits := make([]Hit, 0, len(s.entries))
	for id, vec := range s.entries {
		score, err := Cosine(query, vec)
		if err != nil {
			return nil, err
		}
		hits = append(hits, Hit{ID: id, Score: score})
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Score == hits[j].Score {
			return hits[i].ID < hits[j].ID
		}
		return hits[i].Score > hits[j].Score
	})
	if k >= 0 && k < len(hits) {
		hits = hits[:k]
	}
	return hits, nil
}

// Load reads the backing file when it exists.
func (s *Store) Load() error {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var doc struct {
		Entries []Entry `json:"entries"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return err
	}
	for _, e := range doc.Entries {
		if err := s.Put(e.ID, e.Vector); err != nil {
			return err
		}
	}
	return nil
}

// Save writes all entries to the backing file in sorted id order.
func (s *Store) Save() error {
	doc := struct {
		Dim     int     `json:"dim"`
		Entries []Entry `json:"entries"`
	}{Dim: s.dim, Entries: make([]Entry, 0, len(s.entries))}
	for _, id := range s.IDs() {
		doc.Entries = append(doc.Entries, Entry{ID: id, Vector: s.entries[id]})
	}
	data, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, append(data, '\n'), 0o644)
}
