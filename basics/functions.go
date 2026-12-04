package basics

import "fmt"

func main() {

	// func <name>(parameter list) returnType {
	//code block
	//return vaue
	//}

	// var a int
	// var b int

	// fmt.Println("Enter the value of a: ")
	// fmt.Scanln(&a)

	// fmt.Println("Enter the value of b: ")
	// fmt.Scanln(&b)

	// //sum := add(a, b)
	// fmt.Println(add(a, b))

	// greet := func() {
	// 	fmt.Println("Hello Anonymouse Functions")
	// }

	// greet()

	// operation := add
	// result := operation(a, b)
	// fmt.Println(result)

	// Passing a function as an argument
	result := applyOperations(5, 3, add)
	fmt.Println("5 + 3 = ", result)

	// Returning and using a function
	multiplyBy2 := createMultiplier(2)
	fmt.Println("6 * 2 = ", multiplyBy2(6))

}

func add(a, b int) int {
	return a + b
}

// Function that takes a function as an argument
func applyOperations(x int, y int, operation func(int, int) int) int {
	return operation(x, y)

}

// Function that returns a function
func createMultiplier(factor int) func(int) int {
	return func(x int) int {
		return x * factor
	}
}
