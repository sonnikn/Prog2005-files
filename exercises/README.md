
# Exercises

Utilize these optional exercises to become familiar with GoLang and get up to speed. For Exercises 1-9 we recommend to read and go through the [Go Tour](https://go.dev/tour/list)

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

</details>

<details>
<summary><h2>Exercise 7: Robust Structure and Refactor</h2></summary>

## Information:
GoLang does not have hard requirements for project structures,
but going forward the exercises should follow the suggested project structure at [golang-standards/project-layout](https://github.com/golang-standards/project-layout).

We strongly recommend that for a robust project structure that you follow a project structure, below are some excerpts from the git above.
We advise you read the full git in your own time.

## GoLang Directories:

### `/cmd`

Main applications for this project.

The directory name for each application should match the name of the executable you want to have (e.g., `/cmd/myapp`).

Don't put a lot of code in the application directory. If you think the code can be imported and used in other projects, then it should live in the `/pkg` directory. If the code is not reusable or if you don't want others to reuse it, put that code in the `/internal` directory. You'll be surprised what others will do, so be explicit about your intentions!

It's common to have a small `main` function that imports and invokes the code from the `/internal` and `/pkg` directories and nothing else.

### `/internal`

Private application and library code.
This is the code you don't want others importing in their applications or libraries.
Note that this layout pattern is enforced by the Go compiler itself.

Note that you are not limited to the top level `internal` directory.
You can have more than one `internal` directory at any level of your project tree.

You can optionally add a bit of extra structure to your internal packages
to separate your shared and non-shared internal code.
It's not required (especially for smaller projects),
but it's nice to have visual clues showing the intended package use.
Your actual application code can go in the `/internal/app` directory
(e.g., `/internal/app/myapp`) and the code shared by those apps in the `/internal/pkg` directory
(e.g., `/internal/pkg/myprivlib`).

You use internal directories to make packages private.
If you put a package inside an internal directory,
then other packages can’t import it unless they share a common ancestor.
And it’s the only directory named in Go’s documentation and has special compiler treatment.

### `/pkg`

Library code that's ok to use by external applications (e.g., `/pkg/mypubliclib`).
Other projects will import these libraries expecting them to work, so think twice before you put something here :-)
Note that the `internal` directory is a better way
to ensure your private packages are not importable because it's enforced by Go.
The `/pkg` directory is still a good way to explicitly communicate
that the code in that directory is safe for use by others.

It's also a way to group Go code in one place when your root directory contains lots of non-Go components and directories making it easier to run various Go tools.
It's ok not to use it if your app project is really small and where an extra level of nesting doesn't add much value (unless you really want to :-)). Think about it when it's getting big enough and your root directory gets pretty busy (especially if you have a lot of non-Go app components).

The `pkg` directory origins: The old Go source code used to use `pkg` for its packages and then various Go projects in the community started copying the pattern.

## Service Application Directories

### `/api`

OpenAPI/Swagger specs, JSON schema files, protocol definition files, etc.

## Web Application Directories

### `/web`

Web application specific components: static web assets, server side templates, etc.

## Common Application Directories

### `/configs`

Configuration file templates or default configs.

Put your `confd` or `consul-template` template files here.

### `/build`

Packaging and Continuous Integration.

Put your cloud (AMI), container (Docker),
OS (deb, rpm, pkg) package configurations and scripts in the `/build/package` directory.

Put your CI configurations and scripts in the `/build/ci` directory.
Note that some of the CI tools are very picky about the location of their config files.
Try putting the config files in the `/build/ci` directory linking them to the location where the CI tools expect them
(when possible).

### `/test`

Additional external test apps and test data. Feel free to structure the `/test` directory anyway you want. For bigger projects it makes sense to have a data subdirectory. For example, you can have `/test/data` or `/test/testdata` if you need Go to ignore what's in that directory. Note that Go will also ignore directories or files that begin with "." or "_", so you have more flexibility in terms of how you name your test data directory.

## Other Directories

### `/docs`

Design and user documents (in addition to your godoc generated documentation).

### `/assets`

Other assets to go along with your repository (images, logos, etc).

## Directories You Shouldn't Have!

### `/src`

Some Go projects do have a `src` folder, but it usually happens when the devs came from the Java world where it's a common pattern. If you can help yourself try not to adopt this Java pattern. You really don't want your Go code or Go projects to look like Java :-)

## Example Project Structure:

![Example of a GoLang Project Structure](./assets/img.png)

## Task:
Your task for this exercise is
to refactor your local exercises project into a structured project structure as detailed below:

```
.
├───exercises
│   ├───cmd
│   │   └───exercises
│   │       └───app.go
│   ├───internal
│   │   ├───util
│   │   │   ├───struct
│   │   │   └───const
│   │   └───func
│   │       ├───exercises-0.go
│   │       ├───exercises-1.go
│   │       ├───exercises-2.go
│   │       ├───exercises-3.go
│   │       ├───exercises-4.go
│   │       ├───exercises-5.go
│   │       └───exercises-6.go
│   ├───assests
│   │   ├───img.png
│   │   └───img_1.png
│   └───README.md
├───go.mod
├───.gitignore
└───README.md
```
Once you've refactored the project structure a few changes needs to be done to the exercises:

- The declared packages in the exercises needs to be changed from `main` we recommend `function` or `_func`.
  Since `func` is a keyword in GoLang we prepend a `_` to not cause errors.
- Rename all the `main` functions for all the `exercise-X.go`files to `ExerciseX` (Note: To make a function in a package public, the function needs to start with a capital letter)
- Make sure the `app.go` package is `main`.
- Import the internal func package `import "exercises/exercises/internal/func"`
- Make a single `main` function in the `app.go` file and call the different exercise functions: `_func.ExerciseX()`

</details>

<details>
<summary><h2>Exercise 8: More Types - Pointers, Arrays, Slices, Maps</h2></summary>

## Information:

### Pointers:

Similarly to `C`, Go has pointers. A pointer holds the memory address of a value.

The type `*T` is a pointer to a `T` value.
Its zero value is `nil`.
```go
var p *int
```
The `&` operator generates a pointer to its operand.
```go
i := 42
p = &i
```
The `*` operator denotes the pointer's underlying value.
```go
fmt.Println(*p) // read i through the pointer p
*p = 21         // set i through the pointer p
```
This is known as "dereferencing" or "indirecting".

Unlike `C`, Go has no pointer arithmetic.

Struct fields can be accessed through a struct pointer.

To access the field `X` of a struct when we have the struct pointer `p` we could write `(*p).X`.
However, that notation is cumbersome, so the language permits us instead to write just `p.X`,
without the explicit dereference.

(More on Structs in Exercise 9)

The utility of pointers, like in `C` is that when you provide a function with a parameter what is used is a clone of that parameter.
So the `local` variable in the function does not affect the `package` variable. (Anyone that has done exercise 4, might have encountered this)

So to "edit"
an object from outside a function within a function without needing to return it and assign the new value to the object,
we simply point to it.

i.e. instead of:
```go
var s string

func helloWorld() string {
	hello := "Hello World!"
	return hello
}

func main()  {
	s = helloWorld()
    fmt.Println(s)
}
```
We do:
```go
var s string

func helloWorld(s *string) {
	hello := "Hello World!"
	*s = hello
}

func main()  {
	helloWorld(&s)
    fmt.Println(s)
}
```
Note: the function needs the parameter to be defined as a pointer to the parameters value,
and when we call the function we send the pointer for the variable using `&`.<br>
Secondly, in the function when we update the variable value, we also need to point to the value with `*`.

### Arrays:

The type `[n]T` is an array of `n` values of type `T`.

The expression
```go
var a [10]int
```
declares a variable `a` as an array of ten integers.

An array's length is part of its type, so arrays cannot be resized. This seems limiting, but don't worry; Go provides a convenient way of working with arrays.

### Slices:

An array has a fixed size.
A slice, on the other hand, is a dynamically-sized, flexible view into the elements of an array.
In practice, slices are much more common than arrays.

The type `[]T` is a slice with elements of type `T`.

A slice is formed by specifying two indices, a low and high bound, separated by a colon:
```go
a[low : high]
```
This selects a half-open range which includes the first element, but excludes the last one.

The following expression creates a slice which includes elements 1 through 3 of a:
```go
a[1:4]
```
A slice does not store any data, it just describes a section of an underlying array.

Changing the elements of a slice modifies the corresponding elements of its underlying array.

Other slices that share the same underlying array will see those changes.

A slice literal is like an array literal without the length.

This is an array literal:
```go
[3]bool{true, true, false}
```
And this creates the same array as above, then builds a slice that references it:
```go
[]bool{true, true, false}
```
When slicing, you may omit the high or low bounds to use their defaults instead.

The default is zero for the low bound and the length of the slice for the high bound.

For the array
```go
var a [10]int
```
these slice expressions are equivalent:
```go
a[0:10]
a[:10]
a[0:]
a[:]
```
A slice has both a length and a capacity.

The length of a slice is the number of elements it contains.

The capacity of a slice is the number of elements in the underlying array, counting from the first element in the slice.

The length and capacity of a slice `s` can be obtained using the expressions `len(s)` and `cap(s)`.

You can extend a slice's length by re-slicing it, provided it has sufficient capacity.

The zero value of a slice is `nil`.

A nil slice has a length and capacity of 0 and has no underlying array.

Slices can be created with the built-in make function; this is how you create dynamically-sized arrays.

The make function allocates a zeroed array and returns a slice that refers to that array:
```go
a := make([]int, 5)  // len(a)=5
```
To specify a capacity, pass a third argument to make:
```go
b := make([]int, 0, 5) // len(b)=0, cap(b)=5

b = b[:cap(b)] // len(b)=5, cap(b)=5
b = b[1:]      // len(b)=4, cap(b)=4
```
Slices can contain any type, including other slices.

It is common to append new elements to a slice, and so Go provides a built-in `append` function.
```go
func append(s []T, vs ...T) []T
```
The first parameter `s` of `append` is a slice of type `T`, and the rest are `T` values to append to the slice.

The resulting value of `append` is a slice containing all the elements of the original slice plus the provided values.

If the backing array of `s` is too small to fit all the given values a bigger array will be allocated.
The returned slice will point to the newly allocated array.

### Range:

The range form of the `for` loop iterates over a slice or map. (Map information below)

When ranging over a slice, two values are returned for each iteration. The first is the index, and the second is a copy of the element at that index.

Like in Python, you can skip the index or value by assigning to `_`.

(Note: This can be done to other return values or variables to ignore the return value, you might encounter code examples where instead of doing error handling they suppress the error with `_`.<br> We do *NOT* want to see you doing this!)

```go
for i, _ := range pow
for _, value := range pow
```
If you only want the index, you can omit the second variable.
```go
for i := range pow
```
### Maps:

A map maps keys to values.

The zero value of a map is `nil`. A `nil` map has no keys, nor can keys be added.

The `make` function returns a map of the given type, initialized and ready for use.
```go
var m := make(map[string]int)
```

Map literals are like struct literals, but the keys are required.<br>
(See Exercise 9 for information on Structs)
```go
var m = map[string]int{
    "One": 1,
    "Two": 2,
    "Three": 3,
}
```
If the top-level type is just a type name, you can omit it from the elements of the literal.<br>
(See Exercise 9 for information on Structs, for a more detailed example)

Insert or update an element in map m:
```go
m[key] = elem
```
Retrieve an element:
```go
elem = m[key]
```
Delete an element:
```go
delete(m, key)
```
Test that a key is present with a two-value assignment:
```go
elem, ok = m[key]
```
If `key` is in `m`, `ok` is `true`. If not, `ok` is `false`.

If `key` is not in the map, then `elem` is the zero value for the map's element type.

Note: If `elem` or `ok` have not yet been declared you could use a short declaration form:
```go
elem, ok := m[key]
```

### Extra Information - Functions:
Functions are values too. They can be passed around just like other values.

Function values may be used as function arguments and return values.

Go functions may be closures.
A closure is a function value that references variables from outside its body.
The function may access and assign to the referenced variables; in this sense the function is "bound" to the variables.

For example and playground surrounding this go check out the [Go Tour](https://go.dev/tour/moretypes/24).

## Task:
For this task, you'll be making Tick-Tack-Toe, We've made much of the game already.
But we've not fully written the code out.

Your task is to use the provided information on Pointers, Arrays, Slices and Maps, to complete the Tick-Tack-Toe Game.<br>
Clone the repo or copy the files into your project, full instructions on each element of the code is found in `exercise-8.go`

For your convenience, we've also provided two helper functions: `AllElementsSame` which checks if all the elements in an slice are identical, and a `PrintBoard` function to pretty print the Tick-Tack-Toe board in the console.

NB:
To work with matrices and pointers, GoLang needs parenthesis around the matrix when pointer referenced. Especially in functions:
```go
func matrixFunction(m *[][]int) {
 (*m)[0][0] = 1
}
```

An additional task for this exercise is to document(Comment/Godoc).
Explain the logic of the code and the operations we are doing, how we are performing them,
and why we are doing it this way: i.e using pointers.

</details>

<details>
<summary><h2>Exercise 9: Structs</h2></summary>

## Information:

For those of you familiar with `Python`, `Java` or `C`, The Go `struct` is equivalent to a `dictionary` or a `map`.

A `struct` is a collection of fields.
Struct fields are accessed using a dot.

Object, Key, Value
```go
type Person struct {
	FirstName string
	LastName string
}

func main() {
Prof := Person{}
Prof.FirstName = "Christopher"
Prof.LastName = "Frantz"
fmt.Println(Prof)
}
```

Struct fields can be accessed through a struct pointer.

To access the field `X` of a struct when we have the struct pointer `p` we could write
`(*p).X`.
However, that notation is cumbersome, so the language permits us instead to write just `p.X`,
without the explicit dereference.

A struct literal denotes a newly allocated struct value by listing the values of its fields.

You can list just a subset of fields by using the `Name:` syntax. (And the order of named fields is irrelevant.)

The special prefix `&` returns a pointer to the struct value.

```go
func main() {
TA := Person{FirstName: "Thor"} // LastName defaults to empty string ""
}
```

Another note about structs is that a struct can contain another struct,
for those familiar with `JSON` this is how one would nest data:
i.e:
```go
type Book struct {
Title     string
Authors   []Author
Languages []string
}

// Author represents the structure of an author.
type Author struct {
	Name      string
	BirthYear int
	DeathYear int
}
```
is equivalent to:
```json
{
  "title": "Book1",
  "Authors": [
    {
      "Name": "Author1",
      "BirthYear": 1890,
      "DeathYear": 1965
    },
    {
      "Name": "Author2",
      "BirthYear": 1896,
      "DeathYear": 1985
    }
  ],
  "Languages": ["EN", "NO"]
}
```

## Task:
Within the `internal/util/struct` folder add a file and name it `struct.go`.
Here you layout and make a nested struct of an object of your choosing, (Cars, Makeup, Books, Comics)
but try to plan out what information you want, and how you nest it.<br>
See book example above.

Then within `internal/func` create a new file `exercise-9.go` here you import the structs, and attempt to work out how to add all the desired information for a struct into your object.

</details>
