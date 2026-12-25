package main

import "fmt"

// iterating over the data structures
func main() {
	fmt.Println("Range")
	//iterating over slice
	//var names = []string{"Pankaj", "Rajesh", "Rajesh", "Mukesh", "Dinesh"}
	//using for
	/*for i := 0; i < len(names); i++ {
		fmt.Println("Index", i, "Name", names[i])
	}*/
	//using range
	/*for i, name := range names {
		fmt.Println("Index", i, "Name", name)
	}*/

	//iterating over map
	/*m := map[string]string{"fname": "Pankaj", "lname": "Sinha"}
	for i := 0; i < len(m); i++ {
		fmt.Println("index", i, "fname", m["fname"], "lname", m["lname"])
	}
	for k, v := range m {
		fmt.Println(k, v)
	}*/

	//iterating over string
	//unicode point rune
	for i, c := range "Pankaj" {
		fmt.Println(i, c)         // return unicode
		fmt.Println(i, string(c)) // return string value
	}

}
