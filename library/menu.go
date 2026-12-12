package library

import (
	"bufio"
	"fmt"
	"strings"
)

// RunMenu shows the library console menu until the user chooses 0 (L7).
func RunMenu(scanner *bufio.Scanner) {
	lib := NewLibrary()

	for {
		fmt.Println()
		fmt.Println("=== Library ===")
		fmt.Println("1. Add book  2. Borrow  3. Return  4. List available  0. Back")
		choice := readLine(scanner, "> ")

		switch choice {
		case "1":
			id := readLine(scanner, "ID: ")
			title := readLine(scanner, "Title: ")
			author := readLine(scanner, "Author: ")
			err := lib.AddBook(Book{ID: id, Title: title, Author: author})
			printResult(err, "Book added.")
		case "2":
			id := readLine(scanner, "ID: ")
			printResult(lib.BorrowBook(id), "Book borrowed.")
		case "3":
			id := readLine(scanner, "ID: ")
			printResult(lib.ReturnBook(id), "Book returned.")
		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
			}
			for _, b := range books {
				fmt.Printf("%s | %s | %s\n", b.ID, b.Title, b.Author)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option, try again.")
		}
	}
}

// readLine prints a prompt and returns one trimmed line of input.
// On end of input it returns "0", so every menu exits cleanly.
func readLine(scanner *bufio.Scanner, prompt string) string {
	fmt.Print(prompt)
	if !scanner.Scan() {
		return "0"
	}
	return strings.TrimSpace(scanner.Text())
}

// printResult prints the error if there is one, otherwise the success message.
func printResult(err error, success string) {
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(success)
}
