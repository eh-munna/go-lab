package main

import "fmt"

func main(){
	 // Variable declaration


	 var a int = 10

	 fmt.Println("Value of a:", a);

	 a = 20
	 fmt.Println("New value of a:", a);


	 var b = "New Value"
	 fmt.Println("Value of b:", b)



	 c:= "Short Variable Declaration"
	 fmt.Println("Value of c:", c)

	 c= "New Value"
	 fmt.Println("New value of c:", c)

	//  variable declaration with const

	const cannotChange = "This value cannot be changed"
	// cannotChange = "Trying to change" // This line would cause an error if uncommented
	fmt.Println("Testing const variable:", cannotChange);


	// Try with data types


	const number int = 40;
	fmt.Println("Value of number:", number)

	const text string = "Hello, Go!";
	fmt.Println("Value of text:", text);

	const isStudent bool = true;
	fmt.Println("Value of isStudent:", isStudent);

}