package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/akasaka-11/assignment1/bank"
	"github.com/akasaka-11/assignment1/company"
	"github.com/akasaka-11/assignment1/library"
	"github.com/akasaka-11/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	lib := library.NewLibrary()
	account := &bank.BankAccount{AccountNumber: "KZ-0001", HolderName: "Amir Kadylbek"}

	for {
		fmt.Println("\n=== Assignment 1 ===")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")
		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			library.RunMenu(scanner, lib)
		case "2":
			shapes.RunDemo()
		case "3":
			company.RunDemo()
		case "4":
			bank.RunMenu(scanner, account)
		case "0":
			fmt.Println("Bye!")
			return
		default:
			fmt.Println("Unknown option")
		}
	}
}
