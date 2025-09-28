package main

import "fmt"

type Account struct {
	name    string
	balance int
}

// *int means "pointer to an int" → it stores the address of an int variable
// This function takes a pointer to int, modifies the value at that address,
// and then returns the same pointer.
func changeValueAtAddress(value *int) *int {
	// Dereference the pointer to access the actual int value, then increase it by 10
	*value = *value + 10
	return value
}

// Constructor-like function: creates a new Account and returns its pointer (*Account).
// Returning a pointer avoids copying the whole struct and allows modification later.

func NewAccount(name string, balance int) *Account {
	return &Account{
		name:    name,
		balance: balance,
	}
}

// The main function is the entry point for the entire program.
func main() {

	// Declare an int variable
	var x int = 10
	// Print the address of x using & (address-of operator)
	fmt.Println("Address of x is:", &x)

	// Create a pointer y that stores the address of x
	var y *int = &x
	// Dereference y to get the value stored at that address (10)
	fmt.Println("Value of y is:", *y)

	// Example of passing a pointer to a function
	number := 20
	// Pass the address of number → the function updates the value in place
	var result = changeValueAtAddress(&number)
	// Dereference result to print the updated value (30)
	fmt.Println("Value after change is:", *result)

	// Create a new Account by calling the constructor function
	acc := NewAccount("John", 2000)
	// Printing &acc → address of the pointer itself (not the Account data)
	// If you want to see the account details, just print acc instead.
	fmt.Println("Account details:", &acc)

}
