package main

import "fmt"

var wind = "I am a wind variable"

func main() {

	num := 18

	if num >= 18 {
		var wind = "I am a shadowed wind variable"

		fmt.Println(wind)
	}
	fmt.Println(wind)

}
