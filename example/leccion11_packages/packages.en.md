# 11. Packages and modules

[Español](packages.md) · [English](packages.en.md)

[Execution guide](../../RUNNING.en.md)

## Exactly what this file teaches

go.mod, import, paths, and exported names.

Concrete goals while reading the code:

- Import a local package using the module path declared in go.mod.

## Step by step

1. Open the [source code](packages.go) and read comments in your language.
2. Identify inputs, transformations, and results; predict output before running.
3. Run from the repository root:

```sh
go run ./example/leccion11_packages
```

## Commented code

```go
package main

import (
	"fmt"
	// Import a local package using the module path declared in go.mod.
	"github.com/KaguilarA/go-paso-a-paso/internal/greetings"
)

func main() {
	fmt.Println(greetings.Hello("Go"))
}
```

## Practice and teach

Add another exported function to the helper package.

Explain the result in your own words, change one thing, and rerun. Record an actual error and how you solved it in the learning log.

[Index](../../README.en.md)
