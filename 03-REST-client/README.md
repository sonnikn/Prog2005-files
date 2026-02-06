# REST-client

Exemplifies different types of REST client implementations in Go for basic requests (including implicit and explicit requests). 
This requires to run the server developed under JSON-demo before launching the client. 
You can either do so by manually compiling and running it, or by launching it in a different IDE instance (e.g., 'New Window' in IntelliJ).

## Running demo

Simply run `main.go` and observe output in console. You can variably comment the different request types to explore them in isolation.

## Exploration

- Explore and understand how requests work in Go. Review how to properly initialize, process and terminate requests (see defer).
- Think about use cases in which explicit or implicit requests make sense (there is not 'one right' answer).
- Review how the encoding and decoding only relies on the struct's JSON annotations. The internal struct implementation of client and server are decoupled, increasing independence of both.

## Exercises 
- Improve JSON and error handling.
- Write explicit POST request (the examples only contain an implicit one).
- Adapt the client to use it with different services (e.g., RESTcountries), including URLs and corresponding Go struct (as well as annotations).

