package intermediate

import "fmt"

type person struct {
	name string
	age  int
}

type Employee struct {
	person
	empID  string
	salary float64
}

func (p person) introduce() {
	fmt.Printf("Hi i'm %s and i'm %d years old.\n", p.name, p.age)
}

func (e Employee) introduce() {
	fmt.Printf("Hi i'm %s, employee ID: %s, and i earn %2f.\n", e.name, e.empID, e.salary)
}
func main() {

	emp := Employee{
		person: person{name: "John", age: 30},
		empID:  "E001", salary: 50000,
	}

	fmt.Println("Name:", emp.name)
	fmt.Println("Name:", emp.age)
	fmt.Println("Name:", emp.empID)
	fmt.Println("Name:", emp.salary)

	emp.introduce()

}
