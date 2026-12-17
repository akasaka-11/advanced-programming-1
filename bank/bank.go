package bank

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

type Transaction struct {
	Type   string
	Amount float64
}

type BankAccount struct {
	AccountNumber string
	HolderName    string
	Balance       float64
	Transactions  []Transaction
}

func (a *BankAccount) Deposit(amount float64) error {
	if err := checkAmount(amount); err != nil {
		return err
	}
	a.Balance += amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Deposit", Amount: amount})
	return nil
}

func (a *BankAccount) Withdraw(amount float64) error {
	if err := checkAmount(amount); err != nil {
		return err
	}
	if amount > a.Balance {
		return fmt.Errorf("insufficient funds: balance is %.2f", a.Balance)
	}
	a.Balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Type: "Withdrawal", Amount: amount})
	return nil
}

func (a *BankAccount) GetBalance() float64 {
	return a.Balance
}

func checkAmount(amount float64) error {
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return errors.New("amount must be a finite number")
	}
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}
	return nil
}

func RunMenu(scanner *bufio.Scanner, account *BankAccount) {
	for {
		fmt.Printf("\n=== Bank: %s, %s ===\n", account.AccountNumber, account.HolderName)
		fmt.Println("1. Deposit  2. Withdraw  3. Balance  4. Transaction history  0. Back")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			runOperation(scanner, account.Deposit, "Deposit accepted.")
		case "2":
			runOperation(scanner, account.Withdraw, "Withdrawal accepted.")
		case "3":
			fmt.Printf("Balance: %.2f\n", account.GetBalance())
		case "4":
			printHistory(account.Transactions)
		case "0":
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}

func runOperation(scanner *bufio.Scanner, operation func(float64) error, success string) {
	fmt.Print("Amount: ")
	scanner.Scan()
	amount, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
	if err != nil {
		fmt.Println("Error: amount must be a number")
		return
	}
	if err := operation(amount); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(success)
}

func printHistory(transactions []Transaction) {
	if len(transactions) == 0 {
		fmt.Println("No transactions yet.")
		return
	}
	for i, t := range transactions {
		fmt.Printf("%d. %s: %.2f\n", i+1, t.Type, t.Amount)
	}
}
