package storage

import (
	"fmt"
	"path/filepath"
	"sync"
	"testing"
)

func TestStoreLimitAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "visitors.json")

	s, err := New(path, 100)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	for i := 1; i <= 120; i++ {
		if err := s.Add(Visitor{
			IP:        fmt.Sprintf("10.0.0.%d", i),
			UserAgent: "Chrome · Linux",
		}); err != nil {
			t.Fatalf("Add failed: %v", err)
		}
	}

	recent, total := s.Recent(100)
	if total != 120 {
		t.Fatalf("expected total 120, got %d", total)
	}
	if len(recent) != 100 {
		t.Fatalf("expected 100 items, got %d", len(recent))
	}
	if recent[0].IP != "10.0.0.120" {
		t.Fatalf("expected newest IP 10.0.0.120, got %s", recent[0].IP)
	}

	s2, err := New(path, 100)
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}

	recent2, total2 := s2.Recent(5)
	if total2 != 120 || len(recent2) != 5 || recent2[0].IP != "10.0.0.120" {
		t.Fatalf("unexpected reloaded state: total=%d, len=%d", total2, len(recent2))
	}
}

func TestStoreConcurrentAccess(t *testing.T) {
	path := filepath.Join(t.TempDir(), "visitors.json")
	s, err := New(path, 100)
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			_ = s.Add(Visitor{IP: fmt.Sprintf("192.168.1.%d", id), UserAgent: "Go-Test"})
			_, _ = s.Recent(5)
		}(i)
	}
	wg.Wait()

	_, total := s.Recent(100)
	if total != 20 {
		t.Fatalf("expected total 20, got %d", total)
	}
}
