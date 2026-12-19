// Assignment 1 – Go Basics: a top-level menu that runs one of four exercises.
package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/astanaera04-ai/assignment1/bank"
	"github.com/astanaera04-ai/assignment1/company"
	"github.com/astanaera04-ai/assignment1/library"
	"github.com/astanaera04-ai/assignment1/shapes"
)

func main() {
	// One scanner is shared by all menus, so no input is lost between them.
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println()
		fmt.Println("===== Assignment 1 – Go Basics =====")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")
		if !scanner.Scan() {
			fmt.Println()
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			library.RunMenu(scanner)
		case "2":
			shapes.Run()
		case "3":
			company.Run()
		case "4":
			bank.RunMenu(scanner)
		case "0":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Unknown option, try again.")
		}
	}
}
