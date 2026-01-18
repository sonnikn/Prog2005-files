# Exercise 5: Type Inference and Conversions

## Information
In this exercise, we will expand upon type inference and explore type conversions.

### Type Inference
In the previous task, we mentioned "type inference". This is a mechanism where the compiler can infer, or assume, the variable's type. Suppose the following example:
```go
var i int
j := i // j is an int
```

We explicitly declare `i` as an integer. On the next line, the compiler infers `j`'s type. We can also infer from literals as follow:
```go
i := 42           // int
f := 3.142        // float64
g := 0.867 + 0.5i // complex128
```

### Type Conversion
In some situations, we must convert types to complete some operation. For example, consider the following example:

```go
var population := 5600000
fmt.Println("The population is: " + population)
```

We try to concatenate a string literal with an integer. This does not work, because the concatenation requires two strings. To convert the integer to a string representation, we can use the `strconv` package:

```go
package main

import (
    "fmt"
    "strconv"
)

func main() {
    var population := 5600000
    fmt.Println("The population is: " + strconv.Itoa(population))
}
```

There are other ways to convert types. We can for example convert a string to a float:

```go
func main() {
    var population int = 5600000
    var convertedPopulation float64 = float64(population)
}
```

A common pattern in type conversion is to use the type as if it is a function. In the above example, we convert population to type float64 with `float64(...)`.

## Task:
Short declare two variables `x1` and `y` they should be different datatypes: `int` and `float` or `complex`. <br>
We want to get the hypotenuse from `x` and `y` as such we need to import a mathematical package that can do square root.<br>
However the square root function might require the input to be of a certain datatype, Golang also requires datatypes to be the same datatype to do operations with them.<br>
Therefore you would need to convert the `x1` variable over to the same datatype as `y`, this is your `x2` variable.

But we want the final output to be in integers and the output from the square root function might not provide its return value in `ìnt`, so convert the value from square root function: `v` into `z` as an `int`.<br>

In the code we have also declared a variable for you: `s` we want you to convert `y` into a string to store in this variable. <br>
(Once converted to a string, attempt to write your own code to convert it to an `int` using the `T(v)` conversion. See what happens and reflect over what happened and why.)

*We also want to print formatted strings to debug our conversions and type inferences, as such you are also required to import a format package, like in Exercise 2. <br>
</details>
