package intermediate

import (
	"fmt"
	"strings"
)

func main() {

	// str := "Hello GO!"

	// fmt.Println(len(str))

	// str1 := "Hello"
	// str2 := "World"
	// result := str1 + " " + str2
	// fmt.Println(result)

	// fmt.Println(str[0])
	// fmt.Println(str[1:5])

	// //String conversion

	// num := 18
	// str3 := strconv.Itoa(num)
	// fmt.Println(len(str3))

	// //Strings splitting
	// fruits := "apple, orange, banana"
	// fruits1 := "apple-orange-banana"
	// parts := strings.Split(fruits, ",")
	// parts1 := strings.Split(fruits1, "-")
	// fmt.Println(parts)
	// fmt.Println(parts1)

	// countries := []string{"Germany", "France", "Italy"}
	// joined := strings.Join(countries, ", ")
	// fmt.Println(joined)

	// fmt.Println(strings.Contains(str, "Go?"))

	// replaced := strings.Replace(str, "GO", "World", 1)
	// fmt.Println(replaced)

	// strwspace := " Hello Everyone!  "
	// fmt.Println(strwspace)
	// fmt.Println(strings.TrimSpace(strwspace))

	// fmt.Println(strings.ToLower(strwspace))
	// fmt.Println(strings.ToUpper(strwspace))

	// fmt.Println(strings.Repeat("foo ", 3))

	// fmt.Println(strings.Count("Hello", "l"))
	// fmt.Println(strings.HasPrefix("Hello", "He"))
	// fmt.Println(strings.HasSuffix("Hello", "lo"))

	// str5 := "He1llo, 123 Go 11!"
	// re := regexp.MustCompile(`\d+`)
	// matches := re.FindAllString(str5, -1)
	// fmt.Println(matches)

	// str6 := "Hello, EWETR"
	// fmt.Println(utf8.RuneCountInString(str6))
	// fmt.Println(len(str6))

	var builder strings.Builder

	builder.WriteString("Hello")
	builder.WriteString(", ")
	builder.WriteString("world")

	result := builder.String()
	fmt.Println(result)

	builder.WriteRune(' ')
	builder.WriteString("How are you")

	result = builder.String()
	fmt.Println(result)

	// Reset the builder
	builder.Reset()
	builder.WriteString("Starting Fresh!")
	result = builder.String()
	fmt.Println(result)

}
