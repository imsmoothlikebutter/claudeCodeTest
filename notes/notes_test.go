package notes

import (
	"testing"
	"time"
)

func TestSaveSearchDeleteRoundTrip(t *testing.T) {
	s, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a, _ := s.Save(0, "Groceries", "milk, eggs", t0)
	b, _ := s.Save(0, "", "call mom", t0.Add(time.Hour))
	if b.Title != "Untitled" {
		t.Errorf("want Untitled, got %q", b.Title)
	}
	if _, err := s.Save(0, " ", "", t0); err != ErrEmpty {
		t.Errorf("want ErrEmpty, got %v", err)
	}
	if got := s.Search(""); len(got) != 2 || got[0].ID != b.ID {
		t.Errorf("want newest first, got %+v", got)
	}
	if got := s.Search("EGGS"); len(got) != 1 || got[0].ID != a.ID {
		t.Errorf("search failed: %+v", got)
	}
	if _, err := s.Save(a.ID, "Groceries", "bread", t0.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	s2, err := Load(s.JSON())
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := s2.Get(a.ID); !ok || n.Body != "bread" {
		t.Errorf("round trip lost update: %+v", n)
	}
	if err := s2.Delete(a.ID); err != nil {
		t.Fatal(err)
	}
	if err := s2.Delete(a.ID); err != ErrNotFound {
		t.Errorf("want ErrNotFound, got %v", err)
	}
	if n, _ := s2.Save(0, "new", "", t0); n.ID != 3 {
		t.Errorf("IDs must not be reused, got %d", n.ID)
	}
}

func TestLoadBadJSON(t *testing.T) {
	if _, err := Load("{not json"); err == nil {
		t.Error("expected error")
	}
}
