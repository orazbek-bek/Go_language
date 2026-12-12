// Package library manages a small collection of books (Exercise 1).
package library

import (
	"errors"
	"fmt"
	"sort"
)

// Book is one book in the library (L1).
type Book struct {
	ID         string
	Title      string
	Author     string
	IsBorrowed bool
}

// Library stores books in a map keyed by book ID (L2).
type Library struct {
	books map[string]Book
}

// NewLibrary creates an empty library with an initialized map (L2).
func NewLibrary() *Library {
	return &Library{books: make(map[string]Book)}
}

// AddBook adds a new book. It fails if the ID is empty or already used (L3).
func (l *Library) AddBook(b Book) error {
	if b.ID == "" {
		return errors.New("book ID must not be empty")
	}
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	b.IsBorrowed = false
	l.books[b.ID] = b
	return nil
}

// BorrowBook marks a book as borrowed (L4).
func (l *Library) BorrowBook(id string) error {
	b, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if b.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	// The map stores copies (Book values), so the changed copy
	// must be written back into the map.
	b.IsBorrowed = true
	l.books[id] = b
	return nil
}

// ReturnBook marks a borrowed book as available again (L5).
func (l *Library) ReturnBook(id string) error {
	b, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !b.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	b.IsBorrowed = false
	l.books[id] = b
	return nil
}

// ListAvailableBooks returns only books that are not borrowed (L6).
// Map order is random in Go, so the result is sorted by ID.
func (l *Library) ListAvailableBooks() []Book {
	available := []Book{}
	for _, b := range l.books {
		if !b.IsBorrowed {
			available = append(available, b)
		}
	}
	sort.Slice(available, func(i, j int) bool {
		return available[i].ID < available[j].ID
	})
	return available
}
