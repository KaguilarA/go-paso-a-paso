# 10. Explicit errors

[Español](errors.md) · [English](errors.en.md)

[Execution guide](../../RUNNING.en.md)

## Exactly what this file teaches

error, nil, multiple returns, and checking.

Concrete goals while reading the code:

- Atoi converts text; errors are returned explicitly to the caller.

## Step by step

1. Open the [source code](errors.go) and read comments in your language.
2. Identify inputs, transformations, and results; predict output before running.
3. Run from the repository root:

```sh
go run ./example/leccion10_errors
```

## Commented code

```go
package main

import (
	"fmt"
	"strconv"
)

func parsePositive(text string) (int, error) {
	// Atoi converts text; errors are returned explicitly to the caller.
	value, err := strconv.Atoi(text)
	if err != nil {
		return 0, err
	}
	if value <= 0 {
		return 0, fmt.Errorf("expected positive integer / se esperaba entero positivo")
	}
	return value, nil
}
func main() {
	for _, text := range []string{"42", "oops", "-2"} {
		value, err := parsePositive(text)
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}
		fmt.Println(value)
	}
}
```

## Practice and teach

Add a case for empty input.

Explain the result in your own words, change one thing, and rerun. Record an actual error and how you solved it in the learning log.

[Index](../../README.en.md)
