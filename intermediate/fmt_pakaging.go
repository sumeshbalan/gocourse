package intermediate

import "fmt"

func main() {

	// fmt.Print("Hello")
	// fmt.Print("World")
	// fmt.Print(12, 456)

	// fmt.Println("Hello")
	// fmt.Println("World")
	// fmt.Println(12, 456)

	// name := "Sumesh"
	// age := 44

	// fmt.Printf("Name: %s, Age: %d\n", name, age)
	// fmt.Printf("Binary: %b, Hex: %X\n", age, age)

	// s := fmt.Sprint("Hello ", "World", 123, 456)
	// fmt.Println(s)

	// s = fmt.Sprintln("Hello", "World!", 123, 456)
	// fmt.Println(s)

	// sf := fmt.Sprintf("Name: %s, Age: %d", name, age)
	// fmt.Println(sf)
	// fmt.Println(sf)

	//Scanning

	// var name string
	// var age int

	// fmt.Print("Enter your Name and Age:")
	// //fmt.Scan(&name, &age)
	// fmt.Scanf("%s %d", &name, &age)
	// fmt.Printf("Name: %s, Age: %d", name, age)

	err := checkAge(15)
	if err != nil {
		fmt.Println("Error: ", err)
	}

}

func checkAge(age int) error {
	if age < 18 {
		return fmt.Errorf("Age %d is too young to drive", age)
	}
	return nil
}
