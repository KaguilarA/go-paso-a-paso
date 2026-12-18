// ES: Arrays y slices — arrays_slices.md
// EN: Arrays and slices — arrays_slices.en.md

package main

import "fmt"

func main() {
	// ES: El tamaño forma parte del tipo de un array; un slice referencia un array subyacente.
	// EN: Size is part of an array type; a slice references an underlying array.
	numbers := [3]int{1, 2, 3}
	view := numbers[1:3]
	// ES: append puede reservar otro array; siempre conservamos el slice devuelto.
	// EN: append can allocate another array; always keep its returned slice.
	topics := []string{"Go"}
	topics = append(topics, "SQL")
	for index, topic := range topics {
		fmt.Println(index, topic)
	}
	fmt.Println(view, len(view))
}
