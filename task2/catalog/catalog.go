// Package catalog keeps the e-library's books in memory.
package catalog

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// ErrNotFound is wrapped by every error about a missing book ID.
var ErrNotFound = errors.New("book not found")

// Years a book may be published in.
const (
	MinYear = 1450
	MaxYear = 2026
)

// Book is one record in the catalog.
type Book struct {
	ID        int
	Title     string
	Author    string
	Year      int
	Tags      []string
	Available bool
}

// Store is what the rest of the program needs from a catalog.
// In week 6 a database implementation will satisfy it too.
type Store interface {
	Add(b Book) (int, error)
	Get(id int) (Book, error)
	List() []Book // sorted by ID
	Update(b Book) error
	Delete(id int) error
}

// Compile-time check that *MemoryStore implements Store.
var _ Store = (*MemoryStore)(nil)

// MemoryStore keeps books in a map by ID.
type MemoryStore struct {
	books  map[int]Book
	nextID int
}

// NewMemoryStore returns an empty store whose first ID is 1.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{books: make(map[int]Book), nextID: 1}
}

// Add checks the book, gives it the next ID, marks it available and stores a copy.
func (s *MemoryStore) Add(b Book) (int, error) {
	if err := validate(b); err != nil {
		return 0, fmt.Errorf("add: %w", err)
	}
	b.ID = s.nextID
	b.Available = true
	s.books[b.ID] = copyBook(b)
	s.nextID++
	return b.ID, nil
}

// Get returns a copy of the book with the given ID.
func (s *MemoryStore) Get(id int) (Book, error) {
	b, ok := s.books[id]
	if !ok {
		return Book{}, fmt.Errorf("get %d: %w", id, ErrNotFound)
	}
	return copyBook(b), nil
}

// List returns copies of all books, sorted by ID.
func (s *MemoryStore) List() []Book {
	list := make([]Book, 0, len(s.books))
	for _, b := range s.books {
		list = append(list, copyBook(b))
	}
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return list
}

// Update replaces the stored book that has b.ID.
func (s *MemoryStore) Update(b Book) error {
	if _, ok := s.books[b.ID]; !ok {
		return fmt.Errorf("update %d: %w", b.ID, ErrNotFound)
	}
	if err := validate(b); err != nil {
		return fmt.Errorf("update: %w", err)
	}
	s.books[b.ID] = copyBook(b)
	return nil
}

// Delete removes the book with the given ID.
func (s *MemoryStore) Delete(id int) error {
	if _, ok := s.books[id]; !ok {
		return fmt.Errorf("delete %d: %w", id, ErrNotFound)
	}
	delete(s.books, id)
	return nil
}

func validate(b Book) error {
	if strings.TrimSpace(b.Title) == "" {
		return errors.New("title must not be empty")
	}
	if strings.TrimSpace(b.Author) == "" {
		return errors.New("author must not be empty")
	}
	if b.Year < MinYear || b.Year > MaxYear {
		return fmt.Errorf("year must be between %d and %d", MinYear, MaxYear)
	}
	return nil
}

// copyBook gives the book its own Tags slice, so the store and the
// caller never share one backing array.
func copyBook(b Book) Book {
	if b.Tags != nil {
		tags := make([]string, len(b.Tags))
		copy(tags, b.Tags)
		b.Tags = tags
	}
	return b
}

// The functions below use only the Store interface.

// Search returns the books whose title or author contains query, ignoring case.
func Search(s Store, query string) []Book {
	q := strings.ToLower(query)
	var found []Book
	for _, b := range s.List() {
		if strings.Contains(strings.ToLower(b.Title), q) ||
			strings.Contains(strings.ToLower(b.Author), q) {
			found = append(found, b)
		}
	}
	return found
}

// TagIndex maps each tag to the IDs of the books that have it, in ID order.
func TagIndex(s Store) map[string][]int {
	index := make(map[string][]int)
	for _, b := range s.List() {
		for _, tag := range b.Tags {
			index[tag] = append(index[tag], b.ID)
		}
	}
	return index
}

// Borrow marks an available book as borrowed.
func Borrow(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("borrow: %w", err)
	}
	if !b.Available {
		return fmt.Errorf("borrow: book %d is already borrowed", id)
	}
	b.Available = false
	if err := s.Update(b); err != nil {
		return fmt.Errorf("borrow: %w", err)
	}
	return nil
}

// Return marks a borrowed book as available again.
func Return(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("return: %w", err)
	}
	if b.Available {
		return fmt.Errorf("return: book %d is not borrowed", id)
	}
	b.Available = true
	if err := s.Update(b); err != nil {
		return fmt.Errorf("return: %w", err)
	}
	return nil
}
