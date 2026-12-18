# 04. Conditions and loops

[Español](control_flow.md) · [English](control_flow.en.md)

[Execution guide](../../RUNNING.en.md)

## Exactly what this file teaches

for, if, switch, and accumulators.

Concrete goals while reading the code:

- Go also uses for where other languages use while.
- switch selects an arm; each case does not require a trailing break.

## Step by step

1. Open the [source code](control_flow.go) and read comments in your language.
2. Identify inputs, transformations, and results; predict output before running.
3. Run from the repository root:

```sh
go run ./example/leccion4_control_flow
```

## Commented code

```go
package main

import "fmt"

func main() {
	total := 0
	// Go also uses for where other languages use while.
	for number := 1; number <= 5; number++ {
		total += number
	}
	if total > 10 {
		fmt.Println("large / grande", total)
	}
	// switch selects an arm; each case does not require a trailing break.
	switch total {
	case 15:
		fmt.Println("expected / esperado")
	default:
		fmt.Println("other / otro")
	}
}
```

## Practice and teach

Sum only even numbers from 1 to 10.

Explain the result in your own words, change one thing, and rerun. Record an actual error and how you solved it in the learning log.

[Index](../../README.en.md)
