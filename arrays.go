package basics

import "fmt"

func main() {

	//var arrayName [size]elementType
	fruits := [5]string{"Apple", "Banana", "Mango", "Orange", "Grapes"}
	var arr int

	fmt.Println("Which array do you wat to check:")
	fmt.Scanln(&arr)

	if arr == 1 {
		fmt.Println("The array is: ", fruits[0])
	} else if arr == 2 {
		fmt.Println("The array is: ", fruits[1])
	} else if arr == 3 {
		fmt.Println("The array is: ", fruits[2])
	} else if arr == 4 {
		fmt.Println("The array is: ", fruits[3])
	} else if arr == 5 {
		fmt.Println("The array is: ", fruits[4])
	} else {
		fmt.Println("Invalid input")
	}

}
