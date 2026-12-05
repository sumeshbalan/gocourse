package basics

import "fmt"

func main() {

	//panic(interface{})
	//valid input
	process(10)

	//vinvalid input
	process(-3)
}

func process(input int) {

	defer fmt.Println("Deferred 1")
	defer fmt.Println("Deferred 2")

	if input < 0 {
		fmt.Println("Before Panic")
		panic("Input must be a known-negatve number")

	}
	fmt.Println("Processing input:", input)
}
