# 16. Unit tests

[Español](testing.md) · [English](testing.en.md)

[Execution guide](../../RUNNING.en.md)

## Exactly what this file teaches

testing.T, Test functions, and boundary cases.

Concrete goals while reading the code:

- A small deterministic function is easy to test.
- Tests live in testing_test.go; go run does not execute them.

## Step by step

1. Open the [source code](testing.go) and read comments in your language.
2. Identify inputs, transformations, and results; predict output before running.
3. Run from the repository root:

```sh
go run ./example/leccion16_testing
```

## Commented code

```go
package main

import (
	"fmt"
	"strings"
)

// A small deterministic function is easy to test.
func validTitle(title string) bool { return strings.TrimSpace(title) != "" }
func main() {
	fmt.Println(validTitle("Learn Go"), validTitle(""))
	// Tests live in testing_test.go; go run does not execute them.
}
```

## Practice and teach

Add a whitespace-only case.

Explain the result in your own words, change one thing, and rerun. Record an actual error and how you solved it in the learning log.

[Index](../../README.en.md)
