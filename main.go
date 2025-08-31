package main

import "fmt"

var myVar = "I have initial value"

func main() {
	fmt.Println("Hello, Go!")
	fmt.Println(myVar)
}

func init() {
	fmt.Println(myVar)
	myVar = "My value has been changed!!!"
}



