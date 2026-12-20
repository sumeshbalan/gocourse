package main

import "fmt"

func main() {

	nums := []int{10, 20, 30, 40}
	sub := nums[1:3]

	sub = append(sub, 99)
	sub[0] = 200
	fmt.Println("nums:", nums)
	fmt.Println("sub:", sub)
}
