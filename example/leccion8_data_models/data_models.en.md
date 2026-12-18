# 08. Structs and methods

[Español](data_models.md) · [English](data_models.en.md)

[Execution guide](../../RUNNING.en.md)

## Exactly what this file teaches

type, struct, fields, methods, and pointer receivers.

Concrete goals while reading the code:

- struct groups fields; identifiers starting with an uppercase letter are exported.
- The *Task receiver allows modifying the original task.

## Step by step

1. Open the [source code](data_models.go) and read comments in your language.
2. Identify inputs, transformations, and results; predict output before running.
3. Run from the repository root:

```sh
go run ./example/leccion8_data_models
```

## Commented code

```go
package main

import "fmt"

// struct groups fields; identifiers starting with an uppercase letter are exported.
type Task struct {
	Title     string
	Completed bool
}

// The *Task receiver allows modifying the original task.
func (task *Task) Complete() {
	task.Completed = true
}
func main() {
	task := Task{Title: "Learn Go"}
	task.Complete()
	fmt.Println(task.Title, task.Completed)
}
```

## Practice and teach

Add a priority to the task.

Explain the result in your own words, change one thing, and rerun. Record an actual error and how you solved it in the learning log.

[Index](../../README.en.md)
