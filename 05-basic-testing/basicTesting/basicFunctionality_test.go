package basicTesting

import (
	"testing"
)

/*
This file shows basic unit testing features of Go, but with the assert package instead of built-in testing primitives.
Please read the comments to get a sense of the functionality.
*/

/*
Basic test showing error in case of failure
*/
func TestAdd(t *testing.T) {
	result := add(2, 3)
	expected := 5

	// This is how the test is evaluated
	if result != expected {
		// Ensure to call function on t variable to ensure the testing framework registers the error ...
		t.Errorf("Add(2, 3) = %d; want %d", result, expected)
	}
}

/*
Similar test with call to t.Fatal() (exits execution immediately).
Not recommended unless testing should stop "hard" (i.e., risk of data loss, busy loops, etc.)
*/
func TestAddWithFatal(t *testing.T) {
	result := add(2, 2)

	// Supposed to break!
	expected := 5

	if result != expected {
		// same as before, but now with t.Fatal()
		t.Fatal("Test failed: expected", expected, "but got", result)
	}
	// This line won't execute if the test fails
	t.Log("This won't be logged if Fatal is triggered.")
}

/*
Showcases how subtests can be embedded in test function using t.Run().
Probably rare use case in the context of our work.
*/
func TestAddSubtests(t *testing.T) {
	t.Run("PositiveNumbers", func(t *testing.T) {
		if add(3, 4) != 7 {
			t.Errorf("Add(3, 4) failed")
		}
	})

	t.Run("NegativeNumbers", func(t *testing.T) {
		if add(-3, -4) != -7 {
			t.Errorf("Add(-3, -4) failed")
		}
	})
}
