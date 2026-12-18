# 02. Types and conversions

[Español](types.md) · [English](types.en.md)

[Execution guide](../../RUNNING.en.md)

## Exactly what this file teaches

int, float64, bool, rune, and conversions.

Concrete goals while reading the code:

- A variable declared without a value gets its zero value; int gets 0.
- rune represents a Unicode code point; single quotes do not create a string.
- Different numeric types need explicit conversion to combine them.

## Step by step

1. Open the [source code](types.go) and read comments in your language.
2. Identify inputs, transformations, and results; predict output before running.
3. Run from the repository root:

```sh
go run ./example/leccion2_types
```

## Commented code

```go
package main

import "fmt"

func main() {
	// A variable declared without a value gets its zero value; int gets 0.
	var count int
	price := 9.5
	active := true
	// rune represents a Unicode code point; single quotes do not create a string.
	initial := 'G'
	// Different numeric types need explicit conversion to combine them.
	total := float64(count) + price
	fmt.Printf("%d %.1f %t %c\n", count, total, active, initial)
}
```

## Practice and teach

Display the zero values of string and bool.

Explain the result in your own words, change one thing, and rerun. Record an actual error and how you solved it in the learning log.

[Index](../../README.en.md)
