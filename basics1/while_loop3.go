package main

import "fmt"

func main() {

	secret := "go123"

	p := []string("abc", "123", "go123", "skip")

	for _, value := range p {
		if value == secret {
			fmt.Println("Password is correct")
			break
		}
		fmt.Println("Password is incorrect")
	}

}
