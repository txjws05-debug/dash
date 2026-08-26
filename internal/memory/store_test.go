package memory

import (
	"os"
	"path/filepath"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	store, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	return store
}

func TestSetAndGet(t *testing.T) {
	s := newTestStore(t)

	m := Memory{
		Key:        "test.project.language",
		Value:      "Go",
		Type:       TypeFact,
		Source:     "test.md",
		Confidence: 0.95,
	}

	changed, err := s.Set(m)
	if err != nil {
		t.Fatalf("Set: %v", err)
	}
	if !changed {
		t.Error("expected changed=true for new entry")
	}

	got, err := s.Get("test.project.language")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got == nil {
		t.Fatal("expected memory, got nil")
	}
	if got.Value != "Go" {
		t.Errorf("expected Go, got %s", got.Value)
	}
	if got.Confidence != 0.95 {
		t.Errorf("expected 0.95 confidence, got %f", got.Confidence)
	}
}

func TestSetDuplicateNoChange(t *testing.T) {
	s := newTestStore(t)

	m := Memory{
		Key:        "test.x",
		Value:      "v1",
		Type:       TypeFact,
		Source:     "src.md",
		Confidence: 0.9,
	}

	changed, _ := s.Set(m)
	if !changed {
		t.Error("first Set should return changed=true")
	}

	// Same value, same source: should not record change.
	changed, _ = s.Set(m)
	if changed {
		t.Error("identical Set should return changed=false")
	}

	history, _ := s.GetHistory("test.x")
	if len(history) != 0 {
		t.Errorf("expected 0 history entries, got %d", len(history))
	}
}

func TestSetUpdateWithHistory(t *testing.T) {
	s := newTestStore(t)

	s.Set(Memory{Key: "k", Value: "old", Type: TypeFact, Source: "src", Confidence: 0.8})

	changed, _ := s.Set(Memory{Key: "k", Value: "new", Type: TypeFact, Source: "src", Confidence: 0.9})
	if !changed {
		t.Error("value change should return changed=true")
	}

	// Check value updated.
	m, _ := s.Get("k")
	if m.Value != "new" {
		t.Errorf("expected new, got %s", m.Value)
	}

	// Check history recorded.
	history, _ := s.GetHistory("k")
	if len(history) != 1 {
		t.Fatalf("expected 1 history entry, got %d", len(history))
	}
	if history[0].OldValue != "old" || history[0].NewValue != "new" {
		t.Errorf("history mismatch: old=%s new=%s", history[0].OldValue, history[0].NewValue)
	}
}

func TestFind(t *testing.T) {
	s := newTestStore(t)

	s.Set(Memory{Key: "alpha.project.language", Value: "Go", Type: TypeFact, Confidence: 1.0})
	s.Set(Memory{Key: "alpha.project.framework", Value: "Hugo", Type: TypeFact, Confidence: 1.0})
	s.Set(Memory{Key: "beta.project.language", Value: "Rust", Type: TypeFact, Confidence: 1.0})

	// Global search — "Go" matches both "Go" and "Hugo" because it's a substring search.
	// Use a value that won't appear as a substring in other entries.
	results, _ := s.Find("Rust", "", 10)
	if len(results) != 1 || results[0].Key != "beta.project.language" {
		t.Errorf("expected 1 result for Rust, got %d", len(results))
	}

	// Namespace-scoped search.
	results, _ = s.Find("project", "alpha", 10)
	if len(results) != 2 {
		t.Errorf("expected 2 results for namespace alpha + project, got %d", len(results))
	}

	// No match.
	results, _ = s.Find("Python", "", 10)
	if len(results) != 0 {
		t.Errorf("expected 0 results for Python, got %d", len(results))
	}
}

func TestList(t *testing.T) {
	s := newTestStore(t)

	s.Set(Memory{Key: "ns1.a", Value: "1", Type: TypeFact, Confidence: 1.0})
	s.Set(Memory{Key: "ns1.b", Value: "2", Type: TypeFact, Confidence: 1.0})
	s.Set(Memory{Key: "ns2.c", Value: "3", Type: TypeFact, Confidence: 1.0})

	// List all.
	all, _ := s.List("")
	if len(all) != 3 {
		t.Errorf("expected 3 total, got %d", len(all))
	}

	// List namespace.
	ns1, _ := s.List("ns1")
	if len(ns1) != 2 {
		t.Errorf("expected 2 in ns1, got %d", len(ns1))
	}

	// List namespaces.
	nss, _ := s.ListNamespaces()
	if len(nss) != 2 {
		t.Errorf("expected 2 namespaces, got %d: %v", len(nss), nss)
	}
}

func TestDelete(t *testing.T) {
	s := newTestStore(t)

	s.Set(Memory{Key: "del.me", Value: "x", Type: TypeFact, Confidence: 1.0})

	deleted, _ := s.Delete("del.me")
	if !deleted {
		t.Error("expected deleted=true")
	}

	m, _ := s.Get("del.me")
	if m != nil {
		t.Error("expected nil after delete")
	}
}

func TestGetNonExistent(t *testing.T) {
	s := newTestStore(t)

	m, err := s.Get("does.not.exist")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if m != nil {
		t.Error("expected nil for non-existent key")
	}
}

func TestOpenCreatesDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "path")
	dbPath := filepath.Join(dir, "test.db")

	store, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	store.Close()

	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Error("database file was not created")
	}
}
