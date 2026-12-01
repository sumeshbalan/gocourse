package basics

import "fmt"

func main() {

	var day string

	fmt.Println("enter the day of the week you want to check")
	fmt.Scanln(&day)

	switch day {
	case "Monday", "Tuesday", "Wednesday", "Thursday", "Friday":
		fmt.Println("It's a weekday")
	case "Saturday", "Sunday":
		fmt.Println("It' a weekend")
	default:
		fmt.Println("Pleae enter a valid day")
	}

}
