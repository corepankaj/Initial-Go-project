package main

import (
	"fmt"
	"time"
)

func main() {

	//normal switch
	var i = 2
	switch i {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("Tow")
	case 3:
		fmt.Println("Three")
	default:
		fmt.Println("defult")
	}

	//multipal condition switch
	switch time.Now().Weekday() {

	case time.Saturday, time.Sunday:
		fmt.Println("it's weekend")

	default:
		fmt.Println("it's workday")
	}

	//type switch case
	whoAmi := func(i interface{}) {
		switch i.(type) {
		case int:
			fmt.Println("its an integer")
		case string:
			fmt.Println("its an string")
		case bool:
			fmt.Println("its an bool")
		default:
			fmt.Println("other")
		}

	}
	whoAmi("Pankaj")
}
