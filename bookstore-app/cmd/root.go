package cmd

import (
	"github.com/WP-Tien/bookstore-app/cmd/book"
)

func Excute() {

	book := &book.Book{}

	// book.FetchBooks()
	book.LoadBook()
	book.PrintBook()
}
