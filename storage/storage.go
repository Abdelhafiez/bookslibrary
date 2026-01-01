package storage

import (
	"encoding/json"
	"os"
	"sync"

	"github.com/ahmed/booklibrary/models"
)

type FileStorage struct {
	filePath string
	mu       sync.RWMutex
}

func NewFileStorage(filePath string) *FileStorage {
	return &FileStorage{
		filePath: filePath,
	}
}

// Save saves the library to a JSON file
func (s *FileStorage) Save(library *models.Library) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := json.MarshalIndent(library.ListBooks(), "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.filePath, data, 0644)
}

// Load loads the library from a JSON file
func (s *FileStorage) Load(library *models.Library) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, err := os.ReadFile(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // File doesn't exist yet, return empty library
		}
		return err
	}

	var books []models.Book
	if err := json.Unmarshal(data, &books); err != nil {
		return err
	}

	// Clear existing books and add loaded ones
	for _, book := range books {
		library.AddBook(book)
	}

	return nil
}
