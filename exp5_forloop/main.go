package main

import "fmt"

// In Go, only `for` is used for looping.
func main() {

	//while loop
	/*var i int = 1
	for i <= 15 {
		fmt.Println(i)
		i = i + 1
	}*/

	//infinite loop
	/*for {
		fmt.Println("pankaj")
	}*/

	//classic for loop
	/*for i := 0; i <= 5; i++ {
		fmt.Println(i)
	}*/

	// 1.22 range new features
	for i := range 3 {

		fmt.Println(i)
	}
}
