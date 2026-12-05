package basics

import "fmt"

func main() {

	process(10)

}

func process(i int) {
	defer fmt.Println("Defferred i value: ", i)
	defer fmt.Println("First deferred statement excecuted")
	defer fmt.Println("Second deferred statement excecueted")
	defer fmt.Println("Third deferred statement excecuted")
	i++
	fmt.Println("Normal execution statement")
	fmt.Println("Value of i: ", i)
}
