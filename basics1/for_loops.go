package main

import "fmt"

func main() {

	for i := 1; i <= 10; i++ {
		fmt.Println("Sumesh you are doing good")
	}

	numbers := []int{1, 2, 3, 4, 5}
	for _, value := range numbers {
		fmt.Printf(" Value: %d \n", value)
	}

	names := []string{"Sumesh", "Shiji", "Navneeth", "Pravathi"}
	for index, value := range names {
		fmt.Printf("Value: %d, Name: %s\n", index, value)
	}

	for i := 1; i <= 20; i++ {
		if i%2 == 0 {
			continue
		}
		fmt.Println("The Odd number in this loop:", i)
		if i == 15 {
			break
		}

	}

}
