# 09. Interfaces

[Español](interfaces.md) · [English](interfaces.en.md)

[Execution guide](../../RUNNING.en.md)

## Exactly what this file teaches

Contracts, methods, and implicit implementation.

Concrete goals while reading the code:

- A type satisfies the interface by having its methods; no implements keyword is used.

## Step by step

1. Open the [source code](interfaces.go) and read comments in your language.
2. Identify inputs, transformations, and results; predict output before running.
3. Run from the repository root:

```sh
go run ./example/leccion9_interfaces
```

## Commented code

```go
package main

import "fmt"

// A type satisfies the interface by having its methods; no implements keyword is used.
type Summary interface{ Summary() string }
type Lesson struct{ Title string }

func (lesson Lesson) Summary() string { return "Lesson: " + lesson.Title }
func display(item Summary)            { fmt.Println(item.Summary()) }
func main() {
	display(Lesson{Title: "Interfaces"})
}
```

## Practice and teach

Implement Summary for another type.

Explain the result in your own words, change one thing, and rerun. Record an actual error and how you solved it in the learning log.

[Index](../../README.en.md)
