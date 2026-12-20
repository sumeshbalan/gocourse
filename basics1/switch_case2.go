package main

import "fmt"

func main() {

	fmt.Println(gradeFromScore(95))
	fmt.Println(gradeFromScore(24))
	fmt.Println(gradeFromScore(56))
	fmt.Println(gradeFromScore(75))

}

func gradeFromScore(score int) string {
	switch {
	case score < 0 || score > 100:
		return "Invalid"
	case score >= 90:
		return "Grade A"
	case score >= 80:
		return "Grade B"
	case score >= 70:
		return "Grade C"
	case score >= 60:
		return "Grade D"
	default:
		return "Failed"
	}
}
