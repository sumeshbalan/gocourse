package main

import "fmt"

func main() {

	fruits := []string{"apple", "banana", "mango"}

	for index, value := range fruits {
		fmt.Println(index, ":", value)
	}

}
