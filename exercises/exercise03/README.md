# Exercise 3: Return

## Information:
The `return` keyword returns from a function.

```go
/// A function with an int return type will return an integer.
func add(a, b int) int {
    return a + b
}
```

### What is a Naked Return?
A **naked return** (also called a "bare return") is a `return` statement without explicitly specifying what values to return. This only works when you use **named return values** in the function signature.

**Example with named return values:**
```go
func add(a, b int) (sum int) {
    sum = a + b
    return // naked return - returns the value of 'sum'
}
```

## Task:
Complete both functions in the code to perform an operation on two integer parameters and return the result.

1. **`ret()`**: Use an explicit return (e.g., `return a + b`)
2. **`nakedRet()`**: Use a named return value and naked return (e.g., `(result int)` in signature, then `return` alone)
3. Both functions should perform the same operation

**Experiment:** Try using `return` without a value in a function with and without named return values to see what happens.
```go
func f() int {
    return // Notice there is no apparent return value here
}

func f() (x int) {
return // Notice there is no apparent return value here
}
```
