# basic-testing

Exemplifies testing approaches in Go, including basic unit tests, as well as http testing. Demonstrates the use of the 
third-party `assert` and `require` packages. 

## Running demo

In IDEs, run `basicFunctionality_test.go` (for basic unit tests), `basicFunctionalityWithAsserts_test.go` (for basic unit tests with asserts)
and `httpTesting_test.go` (for http tests).

On the command line:
- Run `go test ./basicTesting` to run example unit tests.
- Run `go test -v ./basicTesting` to run verbose unit tests.
- Run `go test ./...` to run all tests in the current directory.
- Run `go test ./httpTesting` to run http tests.

These commands run tests in the `basicTesting` and `httpTesting` packages, with variable combinations (single files, all files, verbose).

## Exploration

- Review the code to understand operation, specifically the principles of the `testing` package and the `go test` command. 
- Understand the mechanics of the `httptest` package. Note the differences between the recorder-based and client-based 
  http testing approaches.
- Think about use cases for the `assert` and `require` packages (Note: both are third-party packages).

- Check the test coverage report by running `go test -cover ./...` for in `httptesting` folder (or fix the failing test in basic tests first).
- In the same folder, check the test coverage *by function* by running `go test cover -func=coverage`.
- To visualize the coverage, run `go test -coverprofile=coverage ./...` and then `go tool cover -html=coverage` (should open a browser window).

### Potential exercises

- Add more tests to the `basicTesting` package.
- Expands the tests in the `httpTesting` package to cover more http features (e.g., headers, status codes, methods, etc.) and the unused handler.
- Rewrite the tests in `httpTesting` to use the `assert` and/or `require` package comprehensively.
- Add testing to your own assignment. 

