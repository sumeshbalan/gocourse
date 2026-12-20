package main

import "fmt"

func main() {
	scores := map[string]int{
		"math": 85,
		"go":   92,
		"db":   78,
	}

	sum := 0

	for _, score := range scores {
		sum += score
	}

	fmt.Println("Sum of all marks :", sum)
}
