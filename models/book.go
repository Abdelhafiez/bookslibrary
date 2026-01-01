package models

// Book represents a book in the library
type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Year   int    `json:"year"`
}

// Library holds a collection of books
type Library struct {
	books []Book
}

// NewLibrary creates a new Library instance
func NewLibrary() *Library {
	return &Library{
		books: make([]Book, 0),
	}
}

// AddBook adds a new book to the library
func (l *Library) AddBook(b Book) {
	l.books = append(l.books, b)
}

// ListBooks returns all books in the library
func (l *Library) ListBooks() []Book {
	return l.books
}

// GetBookByID finds a book by its ID
func (l *Library) GetBookByID(id int) *Book {
	for _, book := range l.books {
		if book.ID == id {
			return &book
		}
	}
	return nil
}

// UpdateBook updates an existing book
func (l *Library) UpdateBook(id int, updatedBook Book) bool {
	for i, book := range l.books {
		if book.ID == id {
			l.books[i] = updatedBook
			return true
		}
	}
	return false
}

// DeleteBook removes a book from the library
func (l *Library) DeleteBook(id int) bool {
	for i, book := range l.books {
		if book.ID == id {
			l.books = append(l.books[:i], l.books[i+1:]...)
			return true
		}
	}
	return false
}
