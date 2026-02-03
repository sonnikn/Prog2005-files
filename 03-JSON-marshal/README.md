# 03-JSON-marshal

This script demonstrates the use of un/marshalling for the parsing of local, i.e., non-stream, JSON strings.
Note that this use is only valuable for internal handling of JSON-encoded data (e.g., writing to file), but not for use in web services.
Where streaming of data is of concern (as done in web services), please review 02-JSON-demo.

## Running demo

Simply run `main.go` and observe the output. Review the code to learn about the decoding of JSON-encoded data into data structures, and the encoding of data structures as JSON.

## Exploration

Consider rewriting the example to handle other structures (e.g., collections, maps).

