# Exercise 7: Robust Structure and Refactor

## Information:
In this exercise, we will explore project structures in Go.

Go does not have hard requirements for project structures, but introducing structure helps you navigate projects and collaborate effectively. A common pattern is using:

- **`cmd/`** - Contains application entry points (multiple applications can share the same codebase)
- **`internal/`** - Contains private application code that cannot be imported by other projects

### Why Use `cmd/` for Multiple Applications?

When a project has multiple entry points (e.g., development vs. production builds, CLI tools, servers), the `cmd/` directory allows you to:
- Share common code (structs, functions, constants) across applications
- Keep each application's entry point separate and focused
- Avoid code duplication

**Example structure:**
```
[ProjectName]
├───cmd
│   ├───dev
│   │   └───main.go          # Development entry point
│   └───prod
│       └───main.go          # Production entry point
├───internal
│   ├───utility
│   │   ├───structs.go       # Shared data structures
│   │   └───consts.go        # Shared constants
│   └───functions
│       └───operations.go    # Shared business logic
└───go.mod
```

### The `internal/` Directory

Code in `internal/` cannot be imported by projects outside your module. This enforces encapsulation and prevents external dependencies on internal implementation details.

**Resources:**
- [golang-standards/project-layout](https://github.com/golang-standards/project-layout)
- [jesseduffield/lazygit](https://github.com/jesseduffield/lazygit)
- [moby/moby](https://github.com/moby/moby)

## Task:

You are provided with a working Go application in a single `main.go` file. Your task is to refactor this code into a structured project layout.

### Requirements:

1. **Create two separate applications** that share common code:
    - A **debug** application that includes detailed logging and diagnostic output
    - A **main** application with standard output (no debug logs)

2. **Organize shared code** (structs, constants, functions) so both applications can use it without duplication

3. **Choose your own structure** - Consider:
    - Where should application entry points live?
    - How should shared code be organized?
    - What directory structure makes the codebase easy to navigate?

4. **Both applications must:**
    - Build and run successfully
    - Use the same shared structs, constants, and functions
    - Produce different output (debug app shows logs, main app does not)

### Hints:

- Group related code together (e.g., all structs in one place, all constants in another)
- Look at the provided resources for inspiration, but adapt to what makes sense for this project

### Success Criteria:

- No code duplication between the two applications
- Clear separation between entry points and shared logic
- Both applications run with: `go run <path-to-main.go>`