# 07. Pointers and values

[Español](pointers.md) · [English](pointers.en.md)

[Execution guide](../../RUNNING.en.md)

## Exactly what this file teaches

& obtains an address, * dereferences, and pass-by-value.

Concrete goals while reading the code:

- The pointer itself is passed by value, but lets us mutate the integer it points to.
- & takes the address; there is no Rust-style borrow checker.

## Step by step

1. Open the [source code](pointers.go) and read comments in your language.
2. Identify inputs, transformations, and results; predict output before running.
3. Run from the repository root:

```sh
go run ./example/leccion7_pointers
```

## Commented code

```go
package main

import "fmt"

// The pointer itself is passed by value, but lets us mutate the integer it points to.
func increment(value *int) {
	*value += 1
}
func main() {
	count := 1
	// & takes the address; there is no Rust-style borrow checker.
	increment(&count)
	fmt.Println(count)
}
```

## Practice and teach

Write a function that swaps two integers using pointers.

Explain the result in your own words, change one thing, and rerun. Record an actual error and how you solved it in the learning log.

[Index](../../README.en.md)
