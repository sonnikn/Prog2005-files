# Exercise 5: Type Inference and Conversions

## Information:
When declaring a variable without specifying an explicit type (either by using the := syntax or var = expression syntax), the variable's type is inferred from the value on the right hand side.

When the right-hand side of the declaration is typed, the new variable is of that same type:
```go
var i int
j := i // j is an int
```
But when the right-hand side contains an untyped numeric constant, the new variable may be an int, float64, or complex128 depending on the precision of the constant:
```go
i := 42           // int
f := 3.142        // float64
g := 0.867 + 0.5i // complex128
```

The expression `T(v)` converts the value `v` to the type `T`.
```go
i := 42
f := float64(i)
u := int(f)
```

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
