package main

import (
	"fmt"
	"interfaceExample/structs"
)

func main() {

	// Initialize exchange rate
	structs.SetExchangeRate(11.8)

	// Instantiate currencies
	eur := structs.EUR{Amount: 500.00}
	nok := structs.NOK{Amount: 1500.00}

	// Call local function on instance to print conversion directly
	fmt.Println("Direct call to local function on instance:")
	fmt.Println(eur.GenerateString())
	fmt.Println(nok.GenerateString())

	// Alternative: Call interface function that generically prints for any currency.
	fmt.Println("Now call via interface:")
	structs.PrintCurrency(&eur)
	structs.PrintCurrency(&nok)

}
