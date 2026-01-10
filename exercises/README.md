
# Exercises

Utilize these optional exercises to become familiar with GoLang and get up to speed. For Exercises 1-6 we recommend to read and go through the [Go Tour](https://go.dev/tour/list)

<details>
<summary><h2>Exercise 0: Setting up and running GoLang</h2></summary>

## Information:
To initialize a GoLang Project we need to write or initialize the module file for the project (and/or the file).<br>
This file is normally named `go.mod`, but rather than write this ourselves we can auto generate it by initializing the file or project folder using ...

```go
go mod init [folder/file]
```

This will automatically make the GoLang module file.

This is a modification file that contains information like the name of the module, the golang version and dependencies.
This file is not actually meant to be run. To make an executable, we first need a .go file containing go source code.

To actually run the .go file, we can use the `run` command. This command compiles the project into a temporary binary and executes it. This binary is automatically deleted after the process stops.
If we wish to build the project, we can use the `build` command, this command compiles the project into a permanent binary.

```go
go run [file/folder]
go build [file/folder]
```

This works both with absolute and relative paths (e.g., `go build .` attempts to build in the current folder).

## Task:
In the `exercises` folder, initialize the GoLang Module for `exercises` afterwards run the file `exercise-0.go`, finally build the file.
</details>

<details>
<summary><h2>Exercise 1: Imports and Packages</h2></summary>

## Information:
Similar to other languages like Python and C++, GoLang allows for multiple packages to be imported.<br>
To import packages a single `import "package"` line can be declared at top level. GoLang accepts multiple import lines. To do so, we can collect our imports using parentheses `( )`.

A good 'go to' tool to keep in mind for the course to find packages is the [Go Package Databse](https://pkg.go.dev/)<br>
(Hint: Might be beneficial to add this site to your bookmarks/favorites!)

## Task:
Import a format package to replace the `A` in the code of `exercise-1.go`, that will allow us to print formatted strings.
The TA's favorite number is `π`, and everytime you run the code they get a random number of problems.
Can you find one or more packages to import that are able to print the values of Pi and generate random numbers?

Challenge: Attempt to import packages so you can avoid deep sequential function calls i.e x.y.z() keep it at a x.y()
</details>

<details>
<summary><h2>Exercise 2: Functions</h2></summary>

## Information:
In GoLang a function is defined using `func` as shown in the previous exercises. Similar to many statically typed compiled programming languages, Go requires explicit parameter types and return type declarations.

(Take note of the comments. If multiple parameters are of the same datatype, we only need to define the datatype once. Attempt to find out how to do this.)

## Task:
Write out the `swap` and `div` functions: one to reverse the order of the input parameters and one to divide the numbers.
We want the numbers to be decimals. (Take a look at the exercise 4's information for a tip on how to achieve this.)
What is the best way to print the result?<br>
</details>

<details>
<summary><h2>Exercise 3: Returns</h2></summary>

## Information:
GoLang has a `return` operand.<br>
This operand is in most cases used primarily within functions (if not exclusively).

To utilize the `return` operand within a function, the function first needs to be defined with a return type: 

```go
func f(a int) int {
    //function does something to a
    return a
}
````
(TA Note: When you get familiar with making larger functions and start the assignment work, if the last line of your function is "redundant" a good practice is to `inline` the return statement.<br>
Instead of:
```go
ret := a*b
return ret
// or
ret := function(params)
return ret
````
Write the operation into the return.
```go
return a*b
// or
return function(params)
````
)

## Task:
Write out the `ret` and `nakedRet` functions to do a random (Individually chosen) operation on two numbers and return them. Both functions should return a value.
The `ret` function should explicitly state what it returns `return x` with a return statement, while the `nakedRet` function should not explicitly state what it returns with a return statement.(Try to just use a `return` without anything else and see what happens) 
</details>

<details>
<summary><h2>Exercise 4: Types, Variables, Short Declarations, and Constants</h2></summary>

## Information:

GoLang's basic types are:
```go
bool

string

int  int8  int16  int32  int64
uint uint8 uint16 uint32 uint64 uintptr

byte // alias for uint8

rune // alias for int32
// represents a Unicode code point

float32 float64

complex64 complex128
```
The above example shows variables of several types.<br>
The `int`, `uint`, and `uintptr` types are usually 32 bits wide on 32-bit systems and 64 bits wide on 64-bit systems.<br>
**When you need an integer value you should use `int`!** unless you have a **specific** reason to use a sized or unsigned integer type.

The `var` statement declares one or more variables, the type is last.<br>
A `var` statement can be at package or function level, package level is typically referred to as a global level in other languages.
Unlike traditional global level variables, package level variables need to be exported out of the package explicitly.
This is done by capitalizing the name of the variable (`var Export_this` vs `var dont_export_this`).

A `var` declaration can include initializers, one per variable.<br>
If an initializer is present, the type can be omitted; the variable will take the type of the initializer.

Variables declared without an explicit initial value are given their zero value.<br>
The zero value is:

- 0 for numeric types,
- false for the boolean type,
- "" (the empty string) for strings.

Inside a function, the `:=` short assignment statement can be used in place of a var declaration with implicit type.<br>
Outside a function, every statement begins with a keyword (`var`, `func`, and so on), so the `:=` construct is not available.<br>
(TA Note: Remember the `:=` operand! when you start assignments and work on them, knowing about the short form variable declaration will be extremely helpful!)

Constants are declared like variables, but with the `const` keyword.<br>
Constants can be character, string, boolean, or numeric values.<br>
Constants cannot be declared using the := syntax.<br>

## Task:
Declare a single variable, several variables in one statment and a `const` on the package level, with and without initialization. In the `assign` function declare a variable using the short hand operation.<br>

The `assign` function should take one of your variables as a parameter and then assign the `local` variable to your passed package level variable.<br>

See what happens if the declared type in the function and the initialized type or defined type of your package level variables mismatch, you could also attempt to assign a variable value to the `const`.

</details>

<details>
<summary><h2>Exercise 5: Type Inference and Conversions</h2></summary>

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
However the square root function might require the input to be of a certain datatype, GoLang also requires datatypes to be the same datatype to do operations with them.<br>
Therefore you would need to convert the `x1` variable over to the same datatype as `y`, this is your `x2` variable.

But we want the final output to be in integers and the output from the square root function might not provide its return value in `ìnt`, so convert the value from square root function: `v` into `z` as an `int`.<br>

In the code we have also declared a variable for you: `s` we want you to convert `y` into a string to store in this variable. <br>
(Once converted to a string, attempt to write your own code to convert it to an `int` using the `T(v)` conversion. See what happens and reflect over what happened and why.)

*We also want to print formatted strings to debug our conversions and type inferences, as such you are also required to import a format package, like in Exercise 2. <br>
</details>

<details>
<summary><h2>Exercise 6: for, if, else, switch and defer</h2></summary>

## Information:
This information is taken from [Go Tour Flow Control](https://go.dev/tour/flowcontrol/), we recommend you go there to play with the playground, but read the information below as the TA's have added a few more details.

GoLang has only one looping construct, the `for` loop.

The basic `for` loop has three components separated by semicolons:

the init statement: executed before the first iteration
the condition expression: evaluated before every iteration
the post statement: executed at the end of every iteration

The init statement will often be a short variable declaration, and the variables declared there are visible only in the scope of the `for` statement.

The loop will stop iterating once the boolean condition evaluates to `false`. <br>
The init and post statements are optional, at this point you can drop the semicolons: C's `while` is spelled `for` in GoLang.

If you omit the loop condition it loops forever, so an infinite loop is compactly expressed.

Note: Unlike other languages like C, Java, or JavaScript there are no parentheses surrounding the three components of the for statement and the braces `{ }` are always required.

GoLang's `if` statements are similar to its `for` loops; the expression need not be surrounded by parentheses `( )` but the braces `{ }` are required.

Like `for`, the `if` statement can start with a short statement to execute before the condition.

Variables declared by the statement are only in scope until the end of the `if`.

Variables declared inside an `if` short statement are also available inside any of the `else` blocks.

A `switch` statement is a shorter way to write a sequence of `if` - `else` statements. It runs the first case whose value is equal to the condition expression.

GoLang's `switch` is like the one in other languages, except that GoLang only runs the selected case, not all the cases that follow. i.e, the `break` statement that is needed at the end of each case in other languages is provided automatically in GoLang. Another important difference is that GoLang's `switch` cases need not be constants, and the values involved need not be integers.

`switch` cases evaluate cases from top to bottom, stopping when a case succeeds.

(For example,
```go
switch i {
case 0:
case f():
}
```
does not call `f` if i==0.)

`Switch` without a condition is the same as `switch true`.

This construct can be a clean way to write long `if-then-else` chains, as the `break`is not needed if one case is found `true`.
```go
t := time.Now()
switch {
case t.Hour() < 12:
    fmt.Println("Good morning!")
case t.Hour() < 17:
    fmt.Println("Good afternoon.")
default:
    fmt.Println("Good evening.")
}
```
Note: If a `switch` statement should fallback if none of the `case` evaluate `true` (e.g., for debugging), a `default` case is required. If not, the program will continue without matching any cases.<br>
(TA Note: GoLang or your IDE's might complain if you write a `switch` without a `default` case.)

A `defer` statement defers the execution of a function until the surrounding function returns.

The deferred call's arguments are evaluated immediately, but the function call is not executed until the surrounding function returns.

Deferred function calls are pushed onto a stack. When a function returns, its deferred calls are executed in last-in-first-out order.

For instance, the following program will print `counting` then `done` before counting down from 9 to 0:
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
Use the `exercise-6.go` file to write your own file that combines `for`, `if`, `else`, `switch` (with `default`) and `defer`. <br>
The program does not need to do anything important or fancy. You can just do random counting or number operations; just attempt to combine the different statements.

Get familiar with how to use them and how they work.
</details>