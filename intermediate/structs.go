package intermediate

import "fmt"

type Person struct {
	firstName string
	lastName  string
	age       int
	address   Address
	PhoneHomeCell
}

type PhoneHomeCell struct {
	home string
	cell string
}

type Address struct {
	city    string
	country string
}

func (p Person) fullName() string {
	return p.firstName + " " + p.lastName
}

func (p *Person) incrementAgeByOne() {
	p.age++
}

func main() {

	p1 := Person{
		firstName: "Sumesh",
		lastName:  "Vadakkepurakkal",
		age:       44,
		address: Address{
			city:    "Palakkad",
			country: "India",
		},
		PhoneHomeCell: PhoneHomeCell{
			home: "5659423491",
			cell: "6325536725",
		},
	}

	p2 := Person{
		firstName: "Shiji",
		age:       33,
	}

	p2.address.city = "Ponnani"
	p2.address.country = "Malappuram"

	fmt.Println(p1.firstName)
	fmt.Println(p2.firstName)
	fmt.Println(p1.fullName())
	fmt.Println(p1.address)
	fmt.Println(p2.address.country)
	fmt.Println(p1.cell)
	fmt.Println(p2.address.city)
	fmt.Println("Are P1 and P2 Equal", p1 == p2)

	//Anonymouse structs

	user := struct {
		username string
		email    string
	}{
		username: "Balan",
		email:    "balan007@gmail",
	}

	fmt.Println(user.username)
	fmt.Println("Before increment age is ", p1.age)
	p1.incrementAgeByOne()
	fmt.Println("After increment age is ", p1.age)
}
