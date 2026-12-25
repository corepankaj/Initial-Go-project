package main

import (
	"fmt"
)

func shoName(args string) string {
	return args
}

func add(a, b int) int {
	return a + b
}

func maultipaly(a int, b int) int {
	return a * b
}

func getSkill() (string, string, string, string, string) {

	return "Golang", "JavaScript", "Reactjs", "Nodejs", "Expressjs"
}

func getLang() (string, string, string, string) {
	return "java", "node", "express", "html5"
}
func main() {
	/*var name = shoName("Pankaj Ranjan Sinha")
	fmt.Println("Name", name)
	totoalValue := add(60, 90)
	fmt.Println("Total Value", totoalValue)
	multilValue := maultipaly(5, 8)
	fmt.Println("Multi Value", multilValue)*/
	/*skill1, skill2, skill3, skill4, _ := getSkill()
	fmt.Println(skill1)
	fmt.Println(skill2)
	fmt.Println(skill3)
	fmt.Println(skill4)*/

	fmt.Println(getLang())

}
