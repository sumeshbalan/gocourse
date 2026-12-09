package intermediate

import (
	"fmt"
	"unicode/utf8"
)

func main() {

	message := "Hello, Go!"
	message1 := "Hello, \nGo"
	message2 := "Hello, \tGo"
	message3 := "Hello, \rGo"

	rawMessage := `Hello \nGo`

	fmt.Println(message)
	fmt.Println(message1)
	fmt.Println(message2)
	fmt.Println(message3)
	fmt.Println(rawMessage)

	fmt.Println("ENter the lenth of the rawMessage:", len(rawMessage))
	fmt.Println("The first character of message3 is:", message3[2])

	greetings := "Hello "
	name := "Alice"

	fmt.Println(greetings + name)

	str := "Apple"
	str1 := "Banana"
	str3 := "App"

	fmt.Println(str1 < str)
	fmt.Println(str3 < str1)

	for _, char := range message {
		// fmt.Printf(" The Character at index %d is %c\n", i, char)
		fmt.Printf("%v\n", char)
	}

	fmt.Println("Rune Count: ", utf8.RuneCountInString(greetings))

	greetingWithName := greetings + name
	fmt.Println(greetingWithName)

	var ch rune = 'a'

	fmt.Println(ch)
	fmt.Printf("%c", ch)

	cstr := string(ch)
	fmt.Println(cstr)

	fmt.Printf("Type of cstr is %T", cstr)
}
