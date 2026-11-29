package basics

import "fmt"

func main() {

	var age int

	fmt.Println(" Please enter your age: ")
	fmt.Scanln(&age)

	if age >= 18 {
		fmt.Println("You are an adult.")
	} else if age >= 14 {
		fmt.Println("You are a Teen.")
	} else if age <= 13 {
		fmt.Println("You are a child")
	} else {
		fmt.Println("Please provide correct age")
	}
}
