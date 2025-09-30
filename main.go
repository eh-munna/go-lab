package main

import "fmt"

func calculate() (result int) {
	fmt.Println("Initial Result:", result)

	show := func() {
		result = result + 10
		fmt.Println("Inside Closure Result:", result)
	}

	defer show()

	result = 5
	fmt.Println("New Result:", result)

	return

}

func main() {

	var result = calculate()
	fmt.Println("Final Result:", result)
}
