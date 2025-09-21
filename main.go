package main

import "fmt"

// The main function is the entry point for the entire program.
func main() {
	var arr [5]int

	newArr := [5]int{1, 2, 3, 4, 5}

	fruits := [6]string{"Apple", "Banana", "Cherry", "Date", "Elderberry", "Fig"}

	sentences := [3]string{"Hello, World!", "Go is awesome.", "Let's learn Go."}

	fmt.Println(arr)
	fmt.Println(newArr)
	fmt.Println(fruits)
	fmt.Printf("%q\n", sentences)
}
