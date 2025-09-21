package bank

import "fmt"

// The blueprint (struct)
type User struct {
	name           string
	initialBalance int
}

// creating a brand new user as John using the User blueprint.
var user = User{
	name:           "John",
	initialBalance: 1000,
}

// The blueprint (struct)
type Account struct {
	name    string
	balance int
}

// Returns a pointer (an address)
func NewAccount(name string, balance int) *Account {
	// Returns the memory address of the new account
	return &Account{
		name:    name,
		balance: balance,
	}
}

// A function "attached" to the Account type
// This is now a METHOD of the Account type.
func (acc *Account) Deposit(amount int) {
	acc.balance = acc.balance + amount
}

func UserInfo() {
	fmt.Println("Initial Balance:", user.initialBalance)
}
