# Exercise 4: Types, Variables, Short Declarations, and Constants

## Information:

Golang's basic types are:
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

Unhelpfully, the specification states that the `int`, `uint`, and `uintptr` are either 32 bits or 64-bits. In practise, they are usually 32 bits on 32-bit systems and 64 bits on 64-bit systems, but this is a guarantee.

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
(TA Note: Remember the `:=` operator! When you start assignments and work on them, knowing about the short form variable declaration will be extremely helpful!)

Constants are declared like variables, but with the `const` keyword.<br>
Constants can be character, string, boolean, or numeric values.<br>
Constants cannot be declared using the := syntax.<br>

## Task:
Declare a single variable, several variables in one statment and a `const` on the package level, with and without initialization. In the `assign` function declare a variable using the short hand operation.

The `assign` function should take one of your variables as a parameter and then assign the `local` variable to your passed package level variable.

See what happens if the declared type in the function and the initialized type or defined type of your package level variables mismatch, you could also attempt to assign a variable value to the `const`.
