# Exercise 6: Control Flow and Conditionals

## Information:
In this exercise, we will revise control flow and conditionals. The following are included:
- The `for`-loop
- Branches with `if`, `else`
- Conditional with `switch`
- The `defer` keyword

You may find the [Go Tour](https://go.dev/tour/flowcontrol/)'s introduction to control flow useful.

### For Loop
Golang has only one loop construct, the `for` loop. The basic `for` loop has the following three components, separated by semicolons:

- The init statement: executed before the first iteration. It will often be a short variable declaration, and the variables declared there are visible only in the scope of the `for` statement.
- The condition expression: evaluated before every iteration. It will stop iterating once the boolean condition evaluates to `false`.
- The post statement: executed at the end of every iteration

```go
package main

import "fmt"

func main() {
    // init        // condition   // post
	for i := 0;    i < 10;        i++ {
		fmt.Println(i)
	}
}
```

The init and post statements are optional.

### While Loop
As the init and post statements are optional in the for loop, the while loop omits them:

```go
package main

import "fmt"

func main() {
    var i int = 10
    for i < 10 {
        fmt.Println(i)
        i += 1
    }
}
```

### If Statement

In Golang, `if` statements has a familiar syntax. It does have a special property where we can initialise a variable as part of the expression.

```go
package main

import "fmt"

// Do I afford the overpriced orange juice?
func main() {
    // Price of 1L orange juice
    var orangeJuicePrice int = 60
    var balance int = 100
    
    if balance >= orangeJuicePrice {
        fmt.Println("Phew, I do afford that overpriced orange juice.")
    } else {
        fmt.Println("Inflation hurts. Might go with the apple juice instead...")
    }

    // We can also initialise a variable with the if statement
    if appleJuicePrice := 32; balance >= appleJuicePrice {
        fmt.Println("Can afford orange juice!")
    } else {
        fmt.Println("Better luck next time.")
    }
}
```

Variables declared by the statement are only in scope until the end of the `if`. It is noteworthy that variables declared inside an `if` short statement are also available inside any of the `else` blocks.

### Switch Statement

Go supports the `switch` statements, but it differs from most other languages as it only executes the first true condition. The `break` keyword is still supported and is used to break out of a case explicitly (useful if you have branches inside the case). A `switch` without a condition is the same as `switch true`.

```go
t := time.Now()
switch {
case t.Hour() < 12:
    fmt.Println("Good morning!")
case t.Hour() < 17:
    fmt.Println("Good afternoon.")
// Fallback if none of the above evaluates to true.
default:
    fmt.Println("Good evening.")
}
```

Note: Your IDE may complain if you omit the `default` case.

### Defer

According to the [Go Tour](https://go.dev/tour/flowcontrol/13):

> Deferred function calls are pushed onto a stack. When a function returns, its deferred calls are executed in last-in-first-out order.

This is a useful and powerful feature in Golang, and is often used to ensure that resources are cleaned up, e.g. closing file handlers or database connections. The deferred command must be a function, and its arguments are evaluated immediately. The function call is not executed until the surrounding function returns.

In the following example, what will the program print?
```go
func main() {
	fmt.Println("counting")

	for i := 0; i < 10; i++ {
		defer fmt.Println(i)
	}

	fmt.Println("done")
}
```

## Task:
In `exercise-6.go`, we have prepared a template that you can explore the above concepts. How do they differ from languages you are already familiar with?
</details>
