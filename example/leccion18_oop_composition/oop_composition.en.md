# 18. OOP and composition

[Español](oop_composition.md) · [English](oop_composition.en.md)

## Exactly what this file teaches

Objects, state, behavior, encapsulation, polymorphism, and composition. The example completes a task through a service receiving a notification abstraction. The service has a collaborator rather than inheriting from it. A test replaces the collaborator to demonstrate interchangeability.

Go has no classes with inheritance. Structs hold state, methods associate behavior, and interfaces define implicit contracts. Lowercase names are package-private; the example shares package main, so this privacy does not separate files in the same package. TaskService contains a Notifier: composition. Embedding may promote methods but is not class inheritance or a class-subtyping system. Pointer receivers mutate an instance; interfaces do not eliminate the need to handle nil correctly.

[Go and object orientation](https://go.dev/doc/faq#Is_Go_an_object-oriented_language).

Not everything needs a class or interface. A function may suffice for transforming simple data; methods can help with invariants and collaborators. DOP centers design on data and transformations: it is neither a synonym for faster code nor incompatible with objects.


## Run and teach

```sh
go run ./example/leccion18_oop_composition
```

Identify who owns state, who changes it, and which contract allows replacing behavior. Predict output and explain why the service or report holds another value rather than inheriting from it.

```go
package main

import "fmt"

// An interface expresses behavior and is implemented implicitly.
type Notifier interface{ Send(string) string }
type ConsoleNotifier struct{}

func (ConsoleNotifier) Send(message string) string { return "Notice: " + message }

// Lowercase fields are package-private, not private per instance.
type Task struct {
	title     string
	completed bool
}

func (task *Task) Complete() { task.completed = true }

// Composition: the service holds an interface rather than inheriting a base class.
type TaskService struct{ notifier Notifier }

func (service TaskService) Complete(task *Task) string {
	task.Complete()
	return service.notifier.Send(task.title)
}
func main() {
	task := Task{title: "Learn composition"}
	service := TaskService{notifier: ConsoleNotifier{}}
	fmt.Println(service.Complete(&task), task.completed)
}
```

## Practice

Add another implementation without changing the consumer. Compare it with a function transforming explicit data; describe which invariants each design protects.

[README](../../README.en.md) · [Execution guide](../../RUNNING.en.md)
