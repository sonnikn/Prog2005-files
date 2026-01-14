package main

import (
	"fmt"
)
import "github.com/google/uuid"

func main() {

	// Defer ensures execution as last instruction within function scope (i.e., execute at the end).
	defer fmt.Println("hello world")

	// Exemplify the use of UUID dependency
	for i := 0; i < 3; i++ {
		fmt.Println(uuid.New().String())
	}

}
