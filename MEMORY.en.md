# Memory, garbage collection, and cleanup

[Español](MEMORIA.md) · [English](MEMORY.en.md)

## What we want to teach

Distinguish three things: stopping use of a value, reclaiming its memory, and closing external resources. Collecting an object does not necessarily resolve an open file, connection, or subscription it represents.

## Who manages memory

The standard Go runtime includes a tracing GC. It follows reachable references to distinguish live objects from reclaimable memory. Returning from a function does not force immediate return of all memory to the operating system.

## How to clean up correctly

Close files, connections, and HTTP responses explicitly, usually with defer after checking errors. A defer inside a loop runs when the function returns: use a helper function to close on every iteration.

```go
// El scope de la función limita cuánto vive el recurso prestado.
// The function scope limits the borrowed resource lifetime.
func readFirstLine(path string) (string, error) {
    file, err := os.Open(path)
    if err != nil { return "", err }
    defer file.Close()
    scanner := bufio.NewScanner(file)
    if scanner.Scan() { return scanner.Text(), nil }
    return "", scanner.Err()
}
```

This fragment illustrates the idea; a function or method needs its language context and imports. See the resource lessons for complete examples.

## What can go wrong

A small slice may retain a large array. Setting one reference to nil does not free an object when other aliases remain. clear(slice) zeroes elements but does not itself remove the underlying array. Do not use runtime.GC as routine cleanup.

## Teaching exercise

Draw who retains each reference and who owns each resource. Add an alias, early return, or exception and explain what is released, when, and what may remain alive. Distinguish logical bytes, reserved capacity, and OS-reported memory: they do not always decrease together. Do not use sleeps or forced GC to demonstrate a nonexistent guarantee.

## References

[GC de Go](https://go.dev/doc/gc-guide) · [defer](https://go.dev/tour/flowcontrol/12)

[README](README.en.md)
