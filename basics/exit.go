package basics

import (
	"fmt"
	"os"
)

func main() {

	defer fmt.Println("Deferred statement")

	fmt.Println("Starting the main funtion")

	//Exit with status code of 1
	os.Exit(1)

	//This will never be excecuted
	fmt.Println("End of main function")

}
