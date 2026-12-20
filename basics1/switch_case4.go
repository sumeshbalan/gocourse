package main

import "fmt"

func main() {

	var command string
	fmt.Println("Enter the command your command:(Start/Restart/Stop):")
	fmt.Scanln(&command)

	switch {
	case "Restart" == command:
		fmt.Println("Stopping the Service")
		fallthrough
	case "Start" == command:
		fmt.Println("Starting the service")
	case "Stop" == command:
		fmt.Println("Stopping the Service")
	default:
		fmt.Println("unknown command")

	}

}
