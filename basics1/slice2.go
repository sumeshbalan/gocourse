package main

import "fmt"

func main() {

	s := []string{"go", "is", "fast", "and", "safe"}

	a := []string{s[4], s[3], s[2], s[1], s[0]}

	fmt.Println(s)
	fmt.Println(a)
}
