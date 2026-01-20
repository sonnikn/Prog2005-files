# Exercise 8: More Types - Pointers, Arrays, Slices, Maps

## Information:
In this exercise, we will explore pointers, arrays and slices, and maps.

### Pointers
So far, we declare a variable semantically as something that holds a value, e.g. an integer or a boolean value. A pointer is a variable that stores a memory address as its value. You can visit https://go.dev/tour/moretypes/1 to explore pointer syntax in Go. If this concept is unfamiliar or you need a refresher, you can read more about it online or ask us in tutorial sessions.

A pointer in Go can be declared as follow:
```go
var p *int
```
With the `&` (address) operator, we can retrieve the reference to variable.
```go
i := 42
p = &i
```

The asterix (`*`) is both a pointer notation and a dereference operator. Which one it is, depends on its use. In the following example, we use the dereference operator to access and mutate `p`:

```go
fmt.Println(*p) // read i through the pointer p
*p = 21         // set i through the pointer p
```

> NB: Unlike `C`, Go has no pointer arithmetic.

#### Pointer Use-case
By default, function parameters in Go is pass-by-value. That means a "copy" of the variable is passed and mutating this value does not mutate the original value. There are a few caveats to this, e.g. slices. Example:

```go
package main

import "fmt"

func mutatePopulation(population int) {
    population = 7000000
}

func main() {
    population := 5600000
    mutatePopulation(population)
    fmt.Println(population) // output: 5600000
}
```

We can change `mutatePopulation()`, so the original population value is indeed mutated:

```go
func mutatePopulation(population *int) {
    population = 7000000
}
```

As a challenge, you can rewrite the program on your own to fix compile errors. The above change will lead to an error in `main()`.

### Arrays:
Arrays can be declared as follow:
```go
var a [10]int
```

An array's length is part of its type, so arrays cannot be resized. This seems limiting, it is not a problem as Go provides a convenient way of working with arrays.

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
A slice does not store any data, it just describes a section of an underlying array. Changing the elements of a slice modifies the corresponding elements of its underlying array. Other slices that share the same underlying array will see those changes.

A slice literal is like an array literal without the length. For example:
```go
[3]bool{true, true, false}
```
The next example creates the same array as above and builds a slice that references it:
```go
[]bool{true, true, false}
```
When slicing, you may omit the high or low bounds to use their defaults instead. This is 0 for the low bound and the length of the slice for the high bound.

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
A slice has both a length and a capacity. The length of a slice is the number of elements it contains. The capacity of a slice is the number of elements in the underlying array, counting from the first element in the slice. The length and capacity of a slice `s` can be obtained using the expressions `len(s)` and `cap(s)`. You can extend a slice's length by re-slicing it, provided it has sufficient capacity.

The zero value of a slice is `nil`. A nil slice has a length and capacity of 0 and has no underlying array.

Slices can be created with the built-in make function; this is how you create dynamically-sized arrays. `make()` allocates a zeroed array and returns a slice that references the array:
```go
a := make([]int, 5)  // len(a)=5
```
To specify a capacity, pass a third argument to make:
```go
b := make([]int, 0, 5) // len(b)=0, cap(b)=5

b = b[:cap(b)] // len(b)=5, cap(b)=5
b = b[1:]      // len(b)=4, cap(b)=4
```
Slices can contain any type, including other slices. It is common to append new elements to a slice, and so Go provides a built-in `append` function.
```go
func append(s []T, vs ...T) []T
```
The first parameter `s` of `append` is a slice of type `T`, and the rest are `T` values to append to the slice. The resulting value of `append` is a slice containing all the elements of the original slice plus the provided values. If the backing array of `s` is too small to fit all the given values a bigger array will be allocated. The returned slice will point to the newly allocated array.

### Range

The range form of the `for` loop iterates over a slice or map. (Map information below). When ranging over a slice, two values are returned for each iteration. The first is the index, and the second is a copy of the element at that index. Like in Python, you can skip the index or value by assigning to `_`.

```go
for i, _ := range pow
for _, value := range pow
```
If you only want the index, you can omit the second variable.
```go
for i := range pow
```

> NB! `_` is the syntax to ignore a return value. It is commonly used to ignore errors. Errors are useful and prevent unexpected - and possibly dangerous - behaviour, so we advise to handle errors appropriately.

### Map

The Go [map](https://go.dev/blog/maps) is a data structure implemented as a hash table. Effectively, it is a look-up table with keys and values. We can create a map like the following:

```go
// A map with strings as keys, and integers as values
var countryPopulations := make(map[string]int)
```

We can also initialise the map on declaration:

```go
var countryPopulations = map[string]int{
    "Norway": 5600000,
    "Two": 10570000,
    "Three": 5977000,
}
```

Some of the most useful operators to work with maps include the following (suppose we have the map `m`):

| Name | Example | Description |
|:---|:---|:---|
| Insertion | `m[key] = elem` | Insert a new element to the map, or assign an existing key a new value. |
| Lookup | `elem = m[key]` | Retrieve the value associated with a key |
| Deletion | `delete(m, key)` | Delete an element |
| Contains | `elem, ok := m[key]` | Test whether a key is present |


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
