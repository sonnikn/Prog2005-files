package structs

import (
	"time"
)

type Student struct {
	Name    string    `firestore:"name" json:"name"`
	Age     int       `firestore:"age" json:"age"`
	Active  bool      `firestore:"active" json:"active"`
	Created time.Time `firestore:"created" json:"created"`
	Ct      int       `firestore:"ct" json:"ct"`
}
