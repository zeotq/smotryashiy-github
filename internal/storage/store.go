package storage

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Visitor struct {
	IP        string    `json:"ip"`
	UserAgent string    `json:"user_agent"`
	Timestamp time.Time `json:"timestamp"`
}

type snapshot struct {
	TotalPings int64     `json:"total_pings"`
	Visitors   []Visitor `json:"visitors"`
}

type Store struct {
	mu       sync.RWMutex
	filePath string
	maxItems int
	total    int64
	visitors []Visitor
}

func New(filePath string, maxItems int) (*Store, error) {
	if maxItems <= 0 {
		maxItems = 100
	}

	s := &Store{
		filePath: filePath,
		maxItems: maxItems,
		visitors: make([]Visitor, 0, maxItems),
	}

	if err := s.load(); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}

	var snap snapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return err
	}

	s.total = snap.TotalPings
	if len(snap.Visitors) > s.maxItems {
		s.visitors = snap.Visitors[:s.maxItems]
	} else {
		s.visitors = snap.Visitors
	}
	return nil
}

func (s *Store) Add(v Visitor) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if v.Timestamp.IsZero() {
		v.Timestamp = time.Now().UTC()
	}

	s.visitors = append([]Visitor{v}, s.visitors...)
	if len(s.visitors) > s.maxItems {
		s.visitors = s.visitors[:s.maxItems]
	}
	s.total++

	return s.saveLocked()
}

func (s *Store) Recent(limit int) ([]Visitor, int64) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if limit <= 0 || limit > len(s.visitors) {
		limit = len(s.visitors)
	}

	out := make([]Visitor, limit)
	copy(out, s.visitors[:limit])
	return out, s.total
}

func (s *Store) Save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.saveLocked()
}

func (s *Store) saveLocked() error {
	snap := snapshot{
		TotalPings: s.total,
		Visitors:   s.visitors,
	}

	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}

	dir := filepath.Dir(s.filePath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	tmpPath := s.filePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o644); err != nil {
		return err
	}

	return os.Rename(tmpPath, s.filePath)
}
