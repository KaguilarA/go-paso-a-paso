# 05. Arrays and slices

[Español](arrays_slices.md) · [English](arrays_slices.en.md)

[Execution guide](../../RUNNING.en.md)

## Exactly what this file teaches

Fixed length, views, append, and range.

Concrete goals while reading the code:

- Size is part of an array type; a slice references an underlying array.
- append can allocate another array; always keep its returned slice.

## Step by step

1. Open the [source code](arrays_slices.go) and read comments in your language.
2. Identify inputs, transformations, and results; predict output before running.
3. Run from the repository root:

```sh
go run ./example/leccion5_arrays_slices
```

## Commented code

```go
package main

import "fmt"

func main() {
	// Size is part of an array type; a slice references an underlying array.
	numbers := [3]int{1, 2, 3}
	view := numbers[1:3]
	// append can allocate another array; always keep its returned slice.
	topics := []string{"Go"}
	topics = append(topics, "SQL")
	for index, topic := range topics {
		fmt.Println(index, topic)
	}
	fmt.Println(view, len(view))
}
```

## Practice and teach

Modify a slice and observe the underlying array.

Explain the result in your own words, change one thing, and rerun. Record an actual error and how you solved it in the learning log.

[Index](../../README.en.md)
