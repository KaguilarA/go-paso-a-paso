// ES: Goroutines y canales — concurrency.md
// EN: Goroutines and channels — concurrency.en.md

package main

import "fmt"

func main() {
	// ES: Un canal sin búfer sincroniza al emisor y al receptor.
	// EN: An unbuffered channel synchronizes sender and receiver.
	result := make(chan int)
	// ES: go ejecuta esta función concurrentemente; no necesitamos pausas arbitrarias.
	// EN: go runs this function concurrently; arbitrary sleeps are unnecessary.
	go func() { result <- 6 * 7 }()
	value := <-result
	fmt.Println(value)
}
