# 06. Maps and lookups

[Español](maps.md) · [English](maps.en.md)

[Execution guide](../../RUNNING.en.md)

## Exactly what this file teaches

map, keys, counters, and the ok flag.

Concrete goals while reading the code:

- make creates a writable map; reading a missing key produces the zero value.
- The second result distinguishes a missing key from a zero count.

## Step by step

1. Open the [source code](maps.go) and read comments in your language.
2. Identify inputs, transformations, and results; predict output before running.
3. Run from the repository root:

```sh
go run ./example/leccion6_maps
```

## Commented code

```go
package main

import "fmt"

func main() {
	// make creates a writable map; reading a missing key produces the zero value.
	counts := make(map[string]int)
	counts["Go"]++
	// The second result distinguishes a missing key from a zero count.
	value, ok := counts["SQL"]
	fmt.Println(counts["Go"], value, ok)
}
```

## Practice and teach

Count repeated words.

Explain the result in your own words, change one thing, and rerun. Record an actual error and how you solved it in the learning log.

[Index](../../README.en.md)
