package main

import "fmt"

// Arrays is number sequence of specific length
func main() {

	//Zeroed value
	//int -> 0, string-> "", bool->false
	/*var number [4]int
	//add value in array
	number[0] = 1
	number[1] = 2
	number[2] = 3
	//get lenght
	fmt.Println(len(number))
	fmt.Println(number)*/

	//Bool value
	var bool [4]bool
	bool[2] = true
	fmt.Println(bool)

	//string value
	var str [5]string
	str[0] = "pankaj"
	str[1] = "rajesh"
	str[2] = "manoj"
	fmt.Println(str)

	// to declare in a single line
	var names = [3]string{"Pankaj", "Rajesh", "Manoj"}
	fmt.Println(names)

	//2d arrays
	nums := [3][3]int{{4, 6, 7}, {8, 9, 10}, {8, 9}}
	fmt.Println(nums)

	//what is the benifits of use array
	// - fixed size, this is predictable
	// - memory optimazation
	// - Contant time access
}
