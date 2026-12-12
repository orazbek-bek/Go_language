package bank

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

// RunMenu shows the bank console menu until the user chooses 0 (B6).
func RunMenu(scanner *bufio.Scanner) {
	account := &BankAccount{AccountNumber: "KZ-0001", HolderName: "Urazbek Bek"}

	for {
		fmt.Println()
		fmt.Printf("=== Bank (%s, %s) ===\n", account.AccountNumber, account.HolderName)
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		choice := readLine(scanner, "> ")

		switch choice {
		case "1":
			amount, err := readAmount(scanner)
			if err == nil {
				err = account.Deposit(amount)
			}
			printResult(err, "Deposit successful.")
		case "2":
			amount, err := readAmount(scanner)
			if err == nil {
				err = account.Withdraw(amount)
			}
			printResult(err, "Withdrawal successful.")
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			if len(account.Transactions) == 0 {
				fmt.Println("No transactions yet.")
			}
			for i, t := range account.Transactions {
				fmt.Printf("%d. %-8s %10.2f   balance after: %.2f\n",
					i+1, t.Type, t.Amount, t.BalanceAfter)
			}
		case "0":
			return
		default:
			fmt.Println("Unknown option, try again.")
		}
	}
}

// readAmount reads a line and converts it to a float64.
func readAmount(scanner *bufio.Scanner) (float64, error) {
	text := readLine(scanner, "Amount: ")
	amount, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a valid number", text)
	}
	return amount, nil
}

// readLine prints a prompt and returns one trimmed line of input.
// On end of input it returns "0", so the menu exits cleanly.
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
