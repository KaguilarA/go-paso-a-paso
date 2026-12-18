# 13. Files and JSON

[Español](files.md) · [English](files.en.md)

[Execution guide](../../RUNNING.en.md)

## Exactly what this file teaches

os, encoding/json, temporary files, and errors.

Concrete goals while reading the code:

- Cleanup affects only the newly created temporary directory.

## Step by step

1. Open the [source code](files.go) and read comments in your language.
2. Identify inputs, transformations, and results; predict output before running.
3. Run from the repository root:

```sh
go run ./example/leccion13_files
```

## Commented code

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func run() error {
	directory, err := os.MkdirTemp("", "go-lesson-*")
	if err != nil {
		return err
	}
	// Cleanup affects only the newly created temporary directory.
	defer os.RemoveAll(directory)
	path := filepath.Join(directory, "task.json")
	data, err := json.Marshal(map[string]string{"title": "Learn Go"})
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		return err
	}
	loaded, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	fmt.Println(string(loaded))
	return nil
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

## Practice and teach

Read a new field and check its value.

Explain the result in your own words, change one thing, and rerun. Record an actual error and how you solved it in the learning log.

[Index](../../README.en.md)
