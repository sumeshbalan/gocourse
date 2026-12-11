package intermediate

import (
	"errors"
	"fmt"
)

//

func process(data []byte) error {
	if len(data) == 0 {
		return errors.New("Empty data")
	}
	return nil
}

func main() {

	// result, err := sqrt(16)
	// if err != nil {
	// 	fmt.Println(err)
	// 	return
	// }
	// fmt.Println(result)

	// result1, err1 := sqrt(-16)
	// if err1 != nil {
	// 	fmt.Println(err1)
	// 	return
	// }
	// fmt.Println(result1)

	data := []byte{}
	err := process(data)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Data Processed successfully")

}
