# 14. Defer and cleanup

[Español](defer.md) · [English](defer.en.md)

[Execution guide](../../RUNNING.en.md)

## Exactly what this file teaches

Deferred execution, reverse order, and function scope.

Concrete goals while reading the code:

- defer delays the call until the function returns, not until any block ends.

## Step by step

1. Open the [source code](defer.go) and read comments in your language.
2. Identify inputs, transformations, and results; predict output before running.
3. Run from the repository root:

```sh
go run ./example/leccion14_defer
```

## Commented code

```go
package main

import "fmt"

func demonstrate() {
	// defer delays the call until the function returns, not until any block ends.
	defer fmt.Println("closed last / cerrado último")
	defer fmt.Println("closed first / cerrado primero")
	fmt.Println("working / trabajando")
}
func main() { demonstrate() }
```

## Practice and teach

Add a third deferred call and predict the order.

Explain the result in your own words, change one thing, and rerun. Record an actual error and how you solved it in the learning log.

[Index](../../README.en.md)
