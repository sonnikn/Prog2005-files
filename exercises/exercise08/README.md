# Exercise 8: More Types - Pointers, Arrays, Slices, Maps

## Information:
In this exercise, we will explore pointers, arrays and slices, and maps.

### Pointers
Until this point, we declare a variable semantically as something that holds a value, e.g. an integer or a boolean value. A pointer is a variable that stores a memory address as its value. You can visit https://go.dev/tour/moretypes/1 to explore pointer syntax in Go.

<!-- TODO Khai: improve the explanation -->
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
For this task, we are writing the Tick-Tack-Toe. A large portion of the game is already provided. The task is to complete the implementation using pointers, arrays, slices and maps. Instructions are provided in the source code.

The project includes the following two helper functions:`AllElementsSame()` which checks if all the elements in an slice are identical, and a `PrintBoard()` function to pretty print the Tick-Tack-Toe board in the console.

NB: To work with matrices and pointers, Golang needs parenthesis around the matrix when pointer referenced. Especially in functions:
```go
func matrixFunction(m *[][]int) {
 (*m)[0][0] = 1
}
```

An additional task for this exercise is to document(Comment/Godoc). Explain the logic of the code and the operations we are doing, how we are performing them, and why we are doing it this way: i.e using pointers.
