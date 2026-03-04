package basicTesting

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

/*
This file shows basic unit testing features of Go, but here with focus on assert and require packages.
Please read the comments to get a sense of the functionality.
*/

/*
Basic test showing error in case of failure.
A variant of the test in basicFunctionality_test.go, but with assert package functionality.
*/
func TestAddWithAssert(t *testing.T) {
	result := add(2, 3)
	expected := 5

	// This is how the test is evaluated
	/*if result != expected {
		// Ensure to call function on t variable to ensure the testing framework registers the error ...
		t.Errorf("Add(2, 3) = %d; want %d", result, expected)
	}*/

	// This is the same as above, but using the assert package
	assert.Equal(t, expected, result, "Add(2, 3) = %d; want %d", result, expected)

	// This line will execute if the test fails
	t.Log("This will be logged if regular error is triggered.")
}

/*
Similar test with call to t.Fatal() (exits execution immediately).
Not recommended unless testing should stop "hard" (i.e., risk of data loss, busy loops, etc.)
A variant of the test in basicFunctionality_test.go, but with require package (invokes Fatal()).
*/
func TestAddWithFatalWithRequire(t *testing.T) {
	result := add(2, 2)

	// Supposed to break!
	expected := 5

	/*if result != expected {
		// same as before, but now with t.Fatal()
		t.Fatal("Test failed: expected", expected, "but got", result)
	}*/

	// This is the same as above, but using the require package (to ensure termination)
	require.Equal(t, expected, result, "Add(2, 3) = %d; want %d", result, expected)

	// This line won't execute if the test fails
	t.Log("This won't be logged if require.Equal() is triggered.")
}

/*
Showcases how subtests can be embedded in test function using t.Run().
Probably rare use case in the context of our work.
A variant of the test in basicFunctionality_test.go, but with assert package.
*/
func TestAddSubtestsWithAssert(t *testing.T) {
	t.Run("PositiveNumbers", func(t *testing.T) {
		/*if add(3, 4) != 7 {
			t.Errorf("Add(3, 4) failed")
		}*/
		assert.Equal(t, 7, add(3, 4))
	})

	t.Run("NegativeNumbers", func(t *testing.T) {
		/*if add(-3, -4) != -7 {
			t.Errorf("Add(-3, -4) failed")
		}*/
		assert.Equal(t, -7, add(-3, -4))
	})
}
