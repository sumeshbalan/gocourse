package main

import "fmt"

func handleCommand(cmd string) {
	switch cmd {
	case "restart":
		fallthrough
	case "stop":
		fmt.Println("Stopping the service")
		if cmd == "restart" {
			fallthrough
		}
	case "start":
		fmt.Println("Starting the service")
	default:
		fmt.Println("Unknown command")
	}
}

func main() {

	fmt.Println("----- stop ----")
	handleCommand("stop")

	fmt.Println("----- restart ----")
	handleCommand("restart")

	fmt.Println("------ start -----")
	handleCommand("start")

	fmt.Println("--- status ---")
	handleCommand("status")
}
