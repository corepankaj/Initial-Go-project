package main

import (
	"fmt"
	"maps"
)

func main() {

	fmt.Println("Map")
	//Creating Map
	/*var myMap = make(map[string]string)
	//insert value in map
	myMap["name"] = "Pankaj"
	myMap["loc"] = "Noida"

	//get value from the map
	fmt.Println(myMap["name"], myMap["loc"])
	fmt.Println(len(myMap))

	// delete value from map
	//delete(myMap, "loc")
	//fmt.Println(myMap)

	//delete all value from map
	clear(myMap)
	fmt.Println(myMap)*/

	//Create map without make function
	/*var m = map[string]int{"age": 30, "phone": 9654066919}
	fmt.Println(m["phone"])
	fmt.Println(m)
	//check map value
	var v, ok = m["age"]
	println(v) //return value
	if ok {    // return true and false
		fmt.Println("data is avalible")
	} else {
		fmt.Println("data is not avalible")
	}*/

	//check two map Equality
	m1 := map[string]int{"price": 30, "phone": 5}
	m2 := map[string]int{"price": 30, "phone": 5}

	fmt.Println(maps.Equal(m1, m2)) //true
}
