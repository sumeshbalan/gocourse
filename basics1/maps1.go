package main

import "fmt"

func main() {

	coffee := map[string]int{
		"small":  120,
		"medium": 160,
		"large":  200,
	}

	fmt.Println(coffee["medium"])
}
