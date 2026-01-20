# Exercise 0: Setting up and running Golang

## Information:
To initialize a Golang project, we need to write or initialize the module file for the project (and/or the file). This file is normally named `go.mod`. We can auto generate it by initializing the `exercise00` project:

```go
go mod init exercise00
```

This will automatically make the Golang module file.

This file contains the following:
- Module name
- Go version
- Project dependencies (more about this in later exercises)

We can build the project using the following:

```
go build main.go
```

The command produces a binary executable file, e.g. `main.exe` on Windows. Go provides a shortcut to build and run the project at once:

```
go run main.go
```

This works both with absolute and relative paths (e.g. `go build .` attempts to build in the current folder).

## Task:
1. Initialize the Golang module for `exercises00`.
2. Run the file `main.go`.
3. Build the file (how do you execute the binary executable for your operating system?).
