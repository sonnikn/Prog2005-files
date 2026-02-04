# REST-client

Exemplifies a REST client implementation in Go for basic requests. 
This requires to run the server developed under JSON-demo before launching the client. 
You can either do so by manually compiling and running it, or by launching it in a different IDE instance (e.g., 'New Window' in IntelliJ).

## Running demo

Simply run `main.go` and observe output in console. You can variably comment the different request types to explore them in isolation.

## Exploration

- Explore and understand how requests work in Go. Review how to properly initialize, process and terminate requests (see defer).
- See how the encoding and decoding only relies on the struct's JSON annotations. The internal struct of client and server are decoupled.

Exercises: 
- Improve JSON and error handling.
- Adapt the client to use it with different services (e.g., RESTcountries), including URLs and corresponding Go struct (as well as annotations).

