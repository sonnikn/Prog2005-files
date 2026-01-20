# Exercise 3: Return

## Information:
The `return` keyword returns from a function.

```go
/// A function with an int return type will return an integer.
func f(a int) int {
    return a
}
```

## Task:
Complete the `ret()` and `nakedRet()` to perform an arbitrary (individually chosen) operation on two numbers and return them. Both functions should return a value. The `ret` function should explicitly state what it returns `return x` with a return statement, while the `nakedRet` function should not explicitly state what it returns with a return statement.

As an experiment, you can observe what happens if the function returns no value, i.e.

```go
func f(a int) int {
    return // Notice there is no apparent return value here
}
```
