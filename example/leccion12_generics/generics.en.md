# 12. Generics

[Español](generics.md) · [English](generics.en.md)

[Execution guide](../../RUNNING.en.md)

## Exactly what this file teaches

Type parameters, constraints, and inference.

Concrete goals while reading the code:

- T accepts int or float64; the constraint guarantees + is valid.
- Go infers T for each call; arguments within a call must be compatible.

## Step by step

1. Open the [source code](generics.go) and read comments in your language.
2. Identify inputs, transformations, and results; predict output before running.
3. Run from the repository root:

```sh
go run ./example/leccion12_generics
```

## Commented code

```go
package main

import "fmt"

// T accepts int or float64; the constraint guarantees + is valid.
func add[T int | float64](left, right T) T {
	return left + right
}
func main() {
	// Go infers T for each call; arguments within a call must be compatible.
	fmt.Println(add(2, 3), add(1.5, 2.5))
}
```

## Practice and teach

Extend the constraint to accept int64.

Explain the result in your own words, change one thing, and rerun. Record an actual error and how you solved it in the learning log.

[Index](../../README.en.md)
