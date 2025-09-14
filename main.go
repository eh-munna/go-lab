package main

import "fmt"

var myVar = "I have initial value"

func main() {
	fmt.Println("Hello, Go!")
	fmt.Println(myVar)

	greet := func(name string) string {
		return "Hello, " + name + "!"
	}
	fmt.Println(greet("Gopher"))

	result := func(a, b int) int {
		return a + b
	}(5, 7) // immediately invoked

	fmt.Println(result) // 12

}

func init() {
	fmt.Println(myVar)
	myVar = "My value has been changed!!!"
}
