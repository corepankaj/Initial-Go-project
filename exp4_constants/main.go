package main

import "fmt"

// this value access inside the main funciton
const mobile int = 9654066919

// but shorthand value can not access inside the main function
//skill:="golang"

func main() {

	// The constant value cannot be reassigned.
	const name = "Pankaj Ranjan Sinha"
	const age = 38
	const city string = "Noida"

	fmt.Println("Name", name, "Age", age, "City", city, "Mobile", mobile)

	const (
		port int    = 5000
		host string = "localhost"
	)
	fmt.Println("Prot:", port, "Host:", host)
}
