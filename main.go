package main

import (
	"fmt"
	"go-lab/utils"
)

var globalVar = "I am a global variable"

// var anotherGlobal = 42

// func localFunc() {
// localVar := "I am a local variable"
// anotherLocal := 100

// }

func main() {
	fmt.Println(globalVar)
	// fmt.Println(localVar)

	// * call the Add function from utils

	result := utils.Add(3, 5)
	fmt.Println("Sum:", result)
}
