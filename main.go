package main

import "fmt"

// declaring a functions
// suggestRecipe takes an ingredient and returns a suggested recipe
func suggestRecipe(ingredient string) string {
	// switch over the ingredient
	switch ingredient {
	case "sugar":
		// return a recipe using sugar
		return "You can bake a cake."
	case "flour":
		// return a recipe using flour
		return "You can make bread."
	default:
		// return a message if the ingredient is unknown
		return "Unknown ingredient."
	}
}

func getNumbers(param1 int, param2 int) (int, int) {
	add := param1 + param2
	multiply := param1 * param2

	return add, multiply
}

// Print welcome message

func printWelcomeMessage() {
	fmt.Println("Welcome to the Go Lab!")
}

// Get user input

func getUserInput() string {
	var name string

	fmt.Println("Enter your name:")
	fmt.Scanln(&name)
	return ("Hello " + name)
}

func main() {
	age := 26

	if age >= 18 {
		fmt.Println("You are an adult.")
	} else {
		fmt.Println("You are not an adult.")
	}

	const ingredients string = "flour"
	switch ingredients {
	case "sugar":
		fmt.Println("You can bake a cake.")
	case "flour":
		fmt.Println("You can make bread.")
	default:
		fmt.Println("Unknown ingredient.")
	}

	// using function

	result := suggestRecipe("sugar")
	fmt.Println(result)

	add, multiply := getNumbers(5, 10)
	fmt.Println("Addition:", add, "Multiplication:", multiply)

	printWelcomeMessage()

	userInput := getUserInput()
	fmt.Println(userInput)

}
