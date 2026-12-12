// Package bank simulates one bank account (Exercise 4).
package bank

import (
	"errors"
	"fmt"
)

// Transaction records one successful deposit or withdrawal.
type Transaction struct {
	Type         string // "Deposit" or "Withdraw"
	Amount       float64
	BalanceAfter float64
}

// BankAccount holds the account data and its transaction history (B1).
type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

// Deposit adds money to the account. The amount must be greater than 0 (B2, B5).
func (a *BankAccount) Deposit(amount float64) error {
	if amount <= 0 {
		return errors.New("deposit amount must be greater than 0")
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{"Deposit", amount, a.Balance})
	return nil
}

// Withdraw takes money from the account. The amount must be greater than 0
// and not more than the balance (B3, B5).
func (a *BankAccount) Withdraw(amount float64) error {
	if amount <= 0 {
		return errors.New("withdrawal amount must be greater than 0")
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: balance is %.2f", a.Balance)
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{"Withdraw", amount, a.Balance})
	return nil
}

// GetBalance returns the current balance (B4).
func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}
