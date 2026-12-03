// Package notes holds the platform-independent note-taking logic.
package notes

import (
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"
)

// Note is a single note.
type Note struct {
	ID      int64     `json:"id"`
	Title   string    `json:"title"`
	Body    string    `json:"body"`
	Updated time.Time `json:"updated"`
}

// Store is an in-memory collection of notes.
type Store struct {
	Notes  []Note `json:"notes"`
	NextID int64  `json:"nextId"`
}

// ErrEmpty is returned when a note has neither title nor body.
var ErrEmpty = errors.New("note is empty")

// ErrNotFound is returned when no note has the given ID.
var ErrNotFound = errors.New("note not found")

// Load decodes a store from JSON. Empty input yields an empty store.
func Load(data string) (*Store, error) {
	s := &Store{NextID: 1}
	if strings.TrimSpace(data) == "" {
		return s, nil
	}
	if err := json.Unmarshal([]byte(data), s); err != nil {
		return &Store{NextID: 1}, err
	}
	if s.NextID < 1 {
		s.NextID = 1
	}
	return s, nil
}

// JSON encodes the store.
func (s *Store) JSON() string {
	b, _ := json.Marshal(s)
	return string(b)
}

// Save creates a note (id == 0) or updates an existing one.
func (s *Store) Save(id int64, title, body string, now time.Time) (Note, error) {
	title, body = strings.TrimSpace(title), strings.TrimSpace(body)
	if title == "" && body == "" {
		return Note{}, ErrEmpty
	}
	if title == "" {
		title = "Untitled"
	}
	if id == 0 {
		n := Note{ID: s.NextID, Title: title, Body: body, Updated: now}
		s.NextID++
		s.Notes = append(s.Notes, n)
		return n, nil
	}
	for i := range s.Notes {
		if s.Notes[i].ID == id {
			s.Notes[i].Title, s.Notes[i].Body, s.Notes[i].Updated = title, body, now
			return s.Notes[i], nil
		}
	}
	return Note{}, ErrNotFound
}

// Delete removes the note with the given ID.
func (s *Store) Delete(id int64) error {
	for i := range s.Notes {
		if s.Notes[i].ID == id {
			s.Notes = append(s.Notes[:i], s.Notes[i+1:]...)
			return nil
		}
	}
	return ErrNotFound
}

// Get returns the note with the given ID.
func (s *Store) Get(id int64) (Note, bool) {
	for _, n := range s.Notes {
		if n.ID == id {
			return n, true
		}
	}
	return Note{}, false
}

// Search returns notes whose title or body contains query (case-insensitive),
// most recently updated first. An empty query returns all notes.
func (s *Store) Search(query string) []Note {
	q := strings.ToLower(strings.TrimSpace(query))
	out := []Note{}
	for _, n := range s.Notes {
		if q == "" || strings.Contains(strings.ToLower(n.Title), q) || strings.Contains(strings.ToLower(n.Body), q) {
			out = append(out, n)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Updated.After(out[j].Updated) })
	return out
}
