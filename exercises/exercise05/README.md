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
In this task, we will write a small program that computes the hypotenuse of a right angled triangle.

```
      /|
c    / | b
    /  |
    ----
    a

a = adjacent
b = opposite
c = hypotenus
```

The angle between the `a` and `b` is 90 degrees. With respect to `c`, the Pythagorean theorem states that

![c = sqrt(a^2+b^2)](./assets/pythagorean_theorem.png)

*Tasks*:

a. Create the new variables `a=261.0` (type `float`) and `b=348` (type `int`).

b. Compute `c` using the above equation.

c. Print the value of `c` as an integer.
