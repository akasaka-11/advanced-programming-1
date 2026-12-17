package library

import (
	"bufio"
	"errors"
	"fmt"
	"strings"
)

type Book struct {
	ID         string
	Author     string
	Title      string
	IsBorrowed bool
}

type Library struct {
	books map[string]Book
}

func NewLibrary() *Library {
	return &Library{books: make(map[string]Book)}
}

func (l *Library) AddBook(b Book) error {
	if b.ID == "" {
		return errors.New("book ID cannot be empty")
	}
	if _, exists := l.books[b.ID]; exists {
		return fmt.Errorf("book with ID %s already exists", b.ID)
	}
	l.books[b.ID] = b
	return nil
}

func (l *Library) BorrowBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("book %s is already borrowed", id)
	}
	book.IsBorrowed = true
	l.books[id] = book
	return nil
}

func (l *Library) ReturnBook(id string) error {
	book, exists := l.books[id]
	if !exists {
		return fmt.Errorf("book %s not found", id)
	}
	if !book.IsBorrowed {
		return fmt.Errorf("book %s is not borrowed", id)
	}
	book.IsBorrowed = false
	l.books[id] = book
	return nil
}

func (l *Library) ListAvailableBooks() []Book {
	var available []Book
	for _, book := range l.books {
		if !book.IsBorrowed {
			available = append(available, book)
		}
	}
	return available
}

func RunMenu(scanner *bufio.Scanner, lib *Library) {
	for {
		fmt.Println("\n=== Library ===")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			book := Book{
				ID:     prompt(scanner, "ID: "),
				Title:  prompt(scanner, "Title: "),
				Author: prompt(scanner, "Author: "),
			}
			printResult(lib.AddBook(book), "Book added.")
		case "2":
			printResult(lib.BorrowBook(prompt(scanner, "ID: ")), "Book borrowed.")
		case "3":
			printResult(lib.ReturnBook(prompt(scanner, "ID: ")), "Book returned.")
		case "4":
			printBooks(lib.ListAvailableBooks())
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}

func prompt(scanner *bufio.Scanner, label string) string {
	fmt.Print(label)
	scanner.Scan()
	return strings.TrimSpace(scanner.Text())
}

func printResult(err error, success string) {
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(success)
}

func printBooks(books []Book) {
	if len(books) == 0 {
		fmt.Println("No available books.")
		return
	}
	for _, book := range books {
		fmt.Printf("%s: %s, %s\n", book.ID, book.Title, book.Author)
	}
}
