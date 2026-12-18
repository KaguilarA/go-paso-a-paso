# 01. Variables and constants

[Español](variables.md) · [English](variables.en.md)

[Execution guide](../../RUNNING.en.md)

## Exactly what this file teaches

var, :=, inferred types, const, and reassignment.

Concrete goals while reading the code:

- := declares and infers a type inside a function; = reassigns.
- const defines a constant value; var also allows an explicit type.

## Step by step

1. Open the [source code](variables.go) and read comments in your language.
2. Identify inputs, transformations, and results; predict output before running.
3. Run from the repository root:

```sh
go run ./example/leccion1_variables
```

## Commented code

```go
package main

import "fmt"

func main() {
	// := declares and infers a type inside a function; = reassigns.
	count := 1
	count += 1
	// const defines a constant value; var also allows an explicit type.
	const limit = 10
	var language string = "Go"
	fmt.Printf("%s count=%d limit=%d\n", language, count, limit)
}
```

## Practice and teach

Declare another constant and explain where := can be used.

Explain the result in your own words, change one thing, and rerun. Record an actual error and how you solved it in the learning log.

[Index](../../README.en.md)
