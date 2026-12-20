package main

import "fmt"

func main() {

	fmt.Println(dayType("Tuesday"))
	fmt.Println(dayType("Sunday"))
	fmt.Println(dayType("March"))
}

func dayType(day string) string {
	switch day {
	case "Monday", "Tuesday", "Wednesday", "Thursday", "Friday":
		return "Weekday"
	case "Saturday", "Sunday":
		return "Weekend"
	default:
		return "Invalid"
	}
}
