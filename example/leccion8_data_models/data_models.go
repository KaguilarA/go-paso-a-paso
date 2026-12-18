// ES: Structs y métodos — data_models.md
// EN: Structs and methods — data_models.en.md

package main

import "fmt"

// ES: struct agrupa campos; los identificadores con mayúscula inicial se exportan.
// EN: struct groups fields; identifiers starting with an uppercase letter are exported.
type Task struct {
	Title     string
	Completed bool
}

// ES: El receptor *Task permite modificar la tarea original.
// EN: The *Task receiver allows modifying the original task.
func (task *Task) Complete() {
	task.Completed = true
}
func main() {
	task := Task{Title: "Learn Go"}
	task.Complete()
	fmt.Println(task.Title, task.Completed)
}
