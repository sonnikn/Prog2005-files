package main

import (
	"errorHandling/utils"
	"fmt"
	"log"
	"os"
)

func main() {

	res, err := utils.FunctionThrowingError("Input1", "Input2")
	if err != nil {

		// Default printing to stdout
		fmt.Println("Received error:", err.Error())

		// Write directly to stderr
		os.Stderr.WriteString("Produced error ...\n")

		// Logging and termination with non-0 exit code
		log.Fatalln("Received error (Fatalln):", err.Error())

		// Logging error without exiting (need to suppress previous instruction to see this executed, of course)
		log.Println("Received error (Println):", err.Error())

		// Logging in particular format
		log.Printf("%s|%d|%d", err.Error(), 200, 250)

		// Exit out of main
		return
	}

	// Printing actual result (will never apply)
	fmt.Println(res)
}
