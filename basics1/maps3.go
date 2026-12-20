package main

import "fmt"

func main() {

	cart := map[string]int{
		"pen":      2,
		"notebook": 1,
		"eraser":   3,
	}
	delete(cart, "eraser")
	for item := range cart {
		fmt.Println(item)
	}

}
