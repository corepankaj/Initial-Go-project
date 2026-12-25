package main

import (
	"fmt"
)

// slices -> dynamic
// most use construct in golang
// + usefull methods

func main() {

	//uninitialized slice is nil
	var Numbers []int
	//fmt.Println(Numbers == nil) // true
	fmt.Println(len(Numbers))

	/*var num = make([]int, 0, 5) // false
	//capacity -> maximum number of elements can fit
	//fmt.Println(cap(num)) // to get capacity 5
	//fmt.Println(num == nil)
	//fmt.Println(num)
	num = append(num, 1)
	num = append(num, 2)
	num = append(num, 3)
	num = append(num, 4)
	num = append(num, 5)
	num = append(num, 6)
	fmt.Println(num)
	fmt.Println(cap(num)) // 10
	fmt.Println(len(num)) // 6*/

	//copy function
	/*var num = make([]int, 0, 3)
	num = append(num, 1)
	num = append(num, 2)
	num = append(num, 3)
	var num1 = make([]int, len(num))
	copy(num1, num)
	fmt.Println(num, num1)*/

	//Slice operator
	/*var num = []int{1, 2, 3, 4, 5}
	fmt.Println(num[2:5]) // 3, 4, 5
	fmt.Println(num[:3])  //1, 2, 3
	fmt.Println(num[2:])  //3, 4, 5*/

	//Slices method
	/*var num1 = []int{1, 2}
	var num2 = []int{1, 2}
	fmt.Println(slices.Equal(num1, num2))*/

	// 2d slice
	var num = [][]int{{1, 2, 3}, {1, 2, 3}}
	fmt.Println(num)

}
