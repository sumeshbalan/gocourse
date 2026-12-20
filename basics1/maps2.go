package main

import "fmt"

func main() {

	prices := make(map[string]int)

	prices = map[string]int{
		"apple": 50,
	}
	fmt.Println("The Old price of Apple:", prices["apple"])

	prices = map[string]int{
		"apple": 60,
	}
	fmt.Println("Length of the prices", len(prices))

}
