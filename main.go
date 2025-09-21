package main

import (
	"fmt"
	"go-lab/bank"
)

// A constant is a variable whose value cannot be changed.
// We're setting an initial balance of 1000 that can be used elsewhere.
const initialBalance = 1000

// This is a special kind of function called a "closure".
// It's like a factory that creates and returns another function.
// The returned function "remembers" the variables from its parent (like currentBalance).
// The outer function's return type is `func()`, meaning it returns a function that takes no arguments.
func balance() func() {
	// These variables are created ONCE when balance() is first called.
	// They exist only within the scope of this function and are "enclosed"
	// by the function we are about to return.
	currentBalance := initialBalance // Set the starting balance for this specific closure
	deposit := 200                   // Define a fixed deposit amount
	bonus := 30                      // Define a fixed bonus amount

	// Define an inner function, which we will return.
	// This function has access to currentBalance, deposit, and bonus from its parent.
	calcBalance := func() {
		// Each time this inner function is called, it modifies the SAME currentBalance variable
		// that was created when the parent `balance()` function was called.
		currentBalance = currentBalance + deposit + bonus
		println("My Balance:", currentBalance)
	}
	// Return the inner function itself. We are not calling it here (no parentheses).
	// We are returning the function so it can be called later.
	return calcBalance

}

// A simple function to demonstrate creating a user from the bank package.
func AllUsers() {
	// Creates a new account instance using the bank package's NewAccount function.
	user1 := bank.NewAccount("Alice", 1500)
	// Prints the details of the created user object.
	fmt.Println(user1)
}

// The main function is the entry point for the entire program.
func main() {

	// --- Closure Example ---
	// Call the `balance` function. This creates the variables (currentBalance, etc.)
	// and returns the inner `calcBalance` function. `myBalance` is now a function.
	myBalance := balance()

	// Call the function that `myBalance` holds. It calculates and prints 1000 + 200 + 30 = 1230.
	myBalance()

	// Call it again. It remembers that currentBalance is now 1230 and adds 230 again. Prints 1460.
	myBalance()

	// Call it a third time. It remembers currentBalance is 1460. Prints 1690.
	myBalance()

	// --- Bank Package Example ---
	bank.UserInfo() // Call a function from the bank package.
	AllUsers()      // Call our local function which uses the bank package.

	// --- Method Example ---
	// Create another account instance using the bank package.
	acc := bank.NewAccount("Emran", 2000)

	// Call the `Deposit` method directly on the `acc` object.
	// This is the idiomatic Go way to have an object perform an action on itself.
	acc.Deposit(500)

	// Print the final state of the `acc` object to see the result of the deposit.
	fmt.Println(acc)
}
