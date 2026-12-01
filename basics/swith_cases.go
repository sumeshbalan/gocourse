package basics

import "fmt"

func main() {

	var fruit string

	fmt.Println("Enter the fruit you want me to check: ")
	fmt.Scanln(&fruit)

	switch fruit {
	case "apple":
		fmt.Println("It is a n apple:")
	case "banana":
		fmt.Println("It is a banana")
	case "orange":
		fmt.Println("It is an Orange")
	case "grape":
		fmt.Println("It is a grape")
	default:
		fmt.Println("It is an unknown fruit")
	}
}
