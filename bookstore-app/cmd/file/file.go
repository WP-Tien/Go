package file

import (
	"encoding/json"
	"errors"
	"os"
)

// Load Books from file
func Load(books any, filename string) error {
	file, err := os.ReadFile(filename)

	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}

	if len(file) == 0 {
		return err
	}

	err = json.Unmarshal(file, books)
	if err != nil {
		return err
	}

	return nil
}

// Store books to file
func Store(books any, filename string) error {
	data, err := json.MarshalIndent(books, " ", " ")

	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0644)
}
