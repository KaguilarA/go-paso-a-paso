# 15. Goroutines and channels

[Español](concurrency.md) · [English](concurrency.en.md)

[Execution guide](../../RUNNING.en.md)

## Exactly what this file teaches

go, chan, sending, receiving, and synchronization.

Concrete goals while reading the code:

- An unbuffered channel synchronizes sender and receiver.
- go runs this function concurrently; arbitrary sleeps are unnecessary.

## Step by step

1. Open the [source code](concurrency.go) and read comments in your language.
2. Identify inputs, transformations, and results; predict output before running.
3. Run from the repository root:

```sh
go run ./example/leccion15_concurrency
```

## Commented code

```go
package main

import "fmt"

func main() {
	// An unbuffered channel synchronizes sender and receiver.
	result := make(chan int)
	// go runs this function concurrently; arbitrary sleeps are unnecessary.
	go func() { result <- 6 * 7 }()
	value := <-result
	fmt.Println(value)
}
```

## Practice and teach

Send two results and receive them without blocking forever.

Explain the result in your own words, change one thing, and rerun. Record an actual error and how you solved it in the learning log.

[Index](../../README.en.md)
