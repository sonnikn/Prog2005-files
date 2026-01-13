package structs

import "time"

var exchangeRate float64
var exchangeRateTime time.Time

func SetExchangeRate(rate float64) {
	exchangeRate = rate
	exchangeRateTime = time.Now()
}
