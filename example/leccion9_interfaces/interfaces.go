// ES: Interfaces — interfaces.md
// EN: Interfaces — interfaces.en.md

package main

import "fmt"

// ES: Un tipo satisface la interfaz si tiene sus métodos; no escribe implements.
// EN: A type satisfies the interface by having its methods; no implements keyword is used.
type Summary interface{ Summary() string }
type Lesson struct{ Title string }

func (lesson Lesson) Summary() string { return "Lesson: " + lesson.Title }
func display(item Summary)            { fmt.Println(item.Summary()) }
func main() {
	display(Lesson{Title: "Interfaces"})
}
