package main

import "fmt"

func main() {
	for i := 1; i <= 50; i++ {
		if i%7 == 0 {
			fmt.Println("The number divisible by 7 is :", i)
			break
		}
	}
}
