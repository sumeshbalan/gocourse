package intermediate

import "fmt"

type Rectangle struct {
	length float64
	width  float64
}

type Shape struct {
	Rectangle
}

//Method with value reciever
func (r Rectangle) Area() float64 {
	return r.length * r.width
}

//Method with pointer reciever
func (r *Rectangle) Scale(factor float64) {
	r.length *= factor
	r.width *= factor
}

func main() {

	rect := Rectangle{length: 10, width: 9}
	area := rect.Area()
	fmt.Println("Area of Rectangle with width 9 and Length 19 is", area)
	rect.Scale(2)
	area = rect.Area()
	fmt.Println("Area of Rectangle with width 9 and length 10 is", area)

	num := MyInt(-5)
	num1 := MyInt(9)

	fmt.Println(num.IsPositive())
	fmt.Println(num1.IsPositive())
	fmt.Println(num.welcomeMessage())

	s := Shape{Rectangle: Rectangle{length: 10, width: 9}}
	fmt.Println(s.Area())
}

type MyInt int

func (m MyInt) IsPositive() bool {
	return m > 0
}

func (MyInt) welcomeMessage() string {
	return "Welccome to Mynt type"
}
