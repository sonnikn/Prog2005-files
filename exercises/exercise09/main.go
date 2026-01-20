package main

import (
	"fmt"
	"time"
)

// / printMenu prints the main menu with available commands.
func printMenu() {
	fmt.Println("Commands:")
	fmt.Println("[search]: search for an author")
	fmt.Println("[quit]: Exit the program")
}

// / getKeyboardInput returns the user's keyboard inputs.
func getKeyboardInput() string {
	return ""
}

func main() {
	var isProgramTerminated bool = false

	for !isProgramTerminated {
		printMenu()

		var command string = getKeyboardInput()

		switch command {
		case "search":
			// Search for an author
		case "quit":
			// Exit the program (gracefully)
		}

		time.Sleep(2.0 * time.Second)
	}
}
