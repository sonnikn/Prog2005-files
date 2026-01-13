package structs

import (
	"fmt"
	"strconv"
)

// Currency Interface showing the specification of the relevant function
type Currency interface {
	GenerateString() string
}

// NOK struct
type NOK struct {
	Amount float64
}

// EUR struct
type EUR struct {
	Amount float64
}

// GenerateString Implementation of interface function on NOK struct
func (n *NOK) GenerateString() string {
	return "You have " + strconv.Itoa(int(n.Amount)) + " NOK.\n" +
		"This is roughly " + strconv.Itoa(int(n.Amount/exchangeRate)) + " EUR."
}

// GenerateString Implementation of interface function on EUR struct
func (n *EUR) GenerateString() string {
	return "You have " + strconv.Itoa(int(n.Amount)) + " EUR.\n" +
		"This is roughly " + strconv.Itoa(int(n.Amount*exchangeRate)) + " NOK."
}

// PrintCurrency
/* This function allows the injection of any instance implementing the Currency interface (see function signature),
and will internally call the corresponding function implementation, irrespective of specific currency.*/
func PrintCurrency(currency Currency) {
	fmt.Println(currency.GenerateString())
}
