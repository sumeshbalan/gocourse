package basics

import "fmt"

func main() {

	var num int
	fmt.Println("Enter a numbr: ")
	fmt.Scanln(&num)

	switch {
	case num < 10:
		fmt.Println("The number is less than 10")
	case num >= 10 && num < 20:
		fmt.Println("The number is between 10 and 20")
	default:
		fmt.Println("The number is 20 or more")
	}

}
