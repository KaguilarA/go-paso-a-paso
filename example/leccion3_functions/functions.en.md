# 03. Functions and return values

[Español](functions.md) · [English](functions.en.md)

[Execution guide](../../RUNNING.en.md)

## Exactly what this file teaches

func, typed parameters, return, and multiple return values.

Concrete goals while reading the code:

- The names share type int; (int, int) declares two return values.
- := unpacks the two returned values.

## Step by step

1. Open the [source code](functions.go) and read comments in your language.
2. Identify inputs, transformations, and results; predict output before running.
3. Run from the repository root:

```sh
go run ./example/leccion3_functions
```

## Commented code

```go
package main

import "fmt"

// The names share type int; (int, int) declares two return values.
func calculate(left, right int) (int, int) {
	return left + right, left * right
}
func main() {
	// := unpacks the two returned values.
	sum, product := calculate(2, 3)
	fmt.Println(sum, product)
}
```

## Practice and teach

Write a temperature-conversion function.

Explain the result in your own words, change one thing, and rerun. Record an actual error and how you solved it in the learning log.

[Index](../../README.en.md)
