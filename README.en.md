# Go paso a paso

[Español](README.md) · [English](README.en.md)

Learning Go in public with AI support: I ask questions, run examples, modify them, and document what I understand. These lessons are practice material for learning and teaching, not a claim of mastery.

## What is Go?

Go uses static types, native compilation, and garbage collection. Its syntax and standard library support building tools and services; goroutines and channels express concurrency. Unlike Rust, it does not require a borrow checker; unlike JS/TS, it normally compiles to a native executable. [Official documentation](https://go.dev/doc/).

Advantages we practice: explicit code, integrated tools, small interfaces, and concurrency. Tradeoffs remain: error handling takes work, GC has a cost, and goroutines do not prevent every race or deadlock.

## Getting started

Install [Go](https://go.dev/doc/install) (1.22 or newer).

```sh
go run ./example/leccion1_variables
```

[Guide to running each lesson](RUNNING.en.md) · [From zero](docs/en/00_start_here.md)

## Learning path

| Lesson | Code |
| --- | --- |
| [Variables and constants](example/leccion1_variables/variables.en.md) | [variables.go](example/leccion1_variables/variables.go) |
| [Types and conversions](example/leccion2_types/types.en.md) | [types.go](example/leccion2_types/types.go) |
| [Functions and return values](example/leccion3_functions/functions.en.md) | [functions.go](example/leccion3_functions/functions.go) |
| [Conditions and loops](example/leccion4_control_flow/control_flow.en.md) | [control_flow.go](example/leccion4_control_flow/control_flow.go) |
| [Arrays and slices](example/leccion5_arrays_slices/arrays_slices.en.md) | [arrays_slices.go](example/leccion5_arrays_slices/arrays_slices.go) |
| [Maps and lookups](example/leccion6_maps/maps.en.md) | [maps.go](example/leccion6_maps/maps.go) |
| [Pointers and values](example/leccion7_pointers/pointers.en.md) | [pointers.go](example/leccion7_pointers/pointers.go) |
| [Structs and methods](example/leccion8_data_models/data_models.en.md) | [data_models.go](example/leccion8_data_models/data_models.go) |
| [Interfaces](example/leccion9_interfaces/interfaces.en.md) | [interfaces.go](example/leccion9_interfaces/interfaces.go) |
| [Explicit errors](example/leccion10_errors/errors.en.md) | [errors.go](example/leccion10_errors/errors.go) |
| [Packages and modules](example/leccion11_packages/packages.en.md) | [packages.go](example/leccion11_packages/packages.go) |
| [Generics](example/leccion12_generics/generics.en.md) | [generics.go](example/leccion12_generics/generics.go) |
| [Files and JSON](example/leccion13_files/files.en.md) | [files.go](example/leccion13_files/files.go) |
| [Defer and cleanup](example/leccion14_defer/defer.en.md) | [defer.go](example/leccion14_defer/defer.go) |
| [Goroutines and channels](example/leccion15_concurrency/concurrency.en.md) | [concurrency.go](example/leccion15_concurrency/concurrency.go) |
| [Unit tests](example/leccion16_testing/testing.en.md) | [testing.go](example/leccion16_testing/testing.go) |
| [Areas with a menu and validation](example/leccion17_areas/areas.en.md) | [areas.go](example/leccion17_areas/areas.go) |
| [OOP and composition](example/leccion18_oop_composition/oop_composition.en.md) | [oop_composition.go](example/leccion18_oop_composition/oop_composition.go) |

## Verification

```sh
go vet ./...
go test ./...
python tools/verify.py
```

Only the standard library is used. Lesson 17 requests terminal input and validates positive dimensions. The [learning log](docs/en/learning-log.md) starts empty so learning sessions are not invented.

[Rust](https://github.com/KaguilarA/rust-paso-a-paso) · [Go](https://github.com/KaguilarA/go-paso-a-paso) · [Python](https://github.com/KaguilarA/python-paso-a-paso) · [SQL](https://github.com/KaguilarA/sql-paso-a-paso)

## Object orientation

[OOP and composition](example/leccion18_oop_composition/oop_composition.en.md) explains encapsulation, polymorphism, and composition with language-specific examples and limitations.

The `python tools/verify.py` helper requires Python 3.10+; it is optional for running Go. `go test ./...` and `go vet ./...` only require Go.


## Memory and resources

[Garbage collection and memory cleanup](MEMORY.en.md) explains what the runtime does and what you must release explicitly.
