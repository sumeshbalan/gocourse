package main

import "fmt"

func main() {

	sum := 0
	n := 1

	for sum <= 50 {
		sum += n
		n++
	}
	fmt.Println("Sum:", sum)
	fmt.Println(n, "numbers were added")
}
