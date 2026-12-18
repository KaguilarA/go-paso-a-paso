# 17. Áreas con menú y validación

[Español](areas.md) · [English](areas.en.md)

[Guía de ejecución](../../GUIA_EJECUCION.md)

## Qué enseña exactamente este archivo

Menú 1–4, lectura, validación numérica, funciones, precisión y pruebas de sesiones.

Objetivos concretos al leer el código:

- Funciones puras: reciben metros y devuelven metros cuadrados.
- ParseFloat convierte texto; comprobar err no basta: NaN e infinito también son floats.
- Scanner conserva el estado de lectura; io.Writer permite salida real o simulada.
- switch define las preguntas; las figuras de dos dimensiones piden otra medida.
- Verificamos también el resultado para detectar límites de float64.
- Un error de entrada/salida termina con código distinto de cero.

## Paso a paso

1. Abre el [código fuente](areas.go). Lee los comentarios en tu idioma.
2. Identifica entradas, transformaciones y resultados; predice la salida antes de ejecutar.
3. Ejecuta desde la raíz del repositorio:

```sh
go run ./example/leccion17_areas
```

Selecciona 1 cuadrado, 2 triángulo, 3 círculo o 4 rectángulo. Introduce medidas en metros, una por línea, con punto decimal. Texto, cero, negativos, NaN e infinitos se rechazan y la pregunta se repite. El fin de entrada termina con error. Se comprueba también que el área calculada sea finita y positiva.

| Figura | Fórmula | Entrada | Área |
| --- | --- | --- | --- |
| Cuadrado | lado × lado | 4 | 16.00 m² |
| Triángulo | base × altura perpendicular / 2 | 6, 3 | 9.00 m² |
| Círculo | π × radio² | 2 | 12.57 m² |
| Rectángulo | ancho × altura | 5, 3 | 15.00 m² |

La altura del triángulo es perpendicular; el radio no es el diámetro. Los decimales se muestran con dos cifras sin cambiar el valor calculado. Valores positivos muy pequeños pueden mostrarse como 0.00 por el formato.

## Código comentado

```go
package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

// Funciones puras: reciben metros y devuelven metros cuadrados.
func squareArea(side float64) float64             { return side * side }
func triangleArea(base, height float64) float64   { return base * height / 2 }
func circleArea(radius float64) float64           { return math.Pi * radius * radius }
func rectangleArea(width, height float64) float64 { return width * height }

// ParseFloat convierte texto; comprobar err no basta: NaN e infinito también son floats.
func parsePositive(text string) (float64, error) {
	value, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
		return 0, fmt.Errorf("positive finite number required / se requiere número positivo y finito")
	}
	return value, nil
}

// Scanner conserva el estado de lectura; io.Writer permite salida real o simulada.
func readLine(scanner *bufio.Scanner, output io.Writer, prompt string) (string, error) {
	if _, err := fmt.Fprint(output, prompt); err != nil {
		return "", err
	}
	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", io.EOF
	}
	return strings.TrimSpace(scanner.Text()), nil
}
func readPositive(scanner *bufio.Scanner, output io.Writer, prompt string) (float64, error) {
	for {
		text, err := readLine(scanner, output, prompt)
		if err != nil {
			return 0, err
		}
		value, err := parsePositive(text)
		if err == nil {
			return value, nil
		}
		if _, err := fmt.Fprintln(output, "Invalid number / Número inválido: use a positive finite number / usa un positivo finito."); err != nil {
			return 0, err
		}
	}
}
func run(input io.Reader, output io.Writer) error {
	scanner := bufio.NewScanner(input)
	if _, err := fmt.Fprintln(output, "1. Cuadrado / Square\n2. Triángulo / Triangle\n3. Círculo / Circle\n4. Rectángulo / Rectangle"); err != nil {
		return err
	}
	choice := ""
	for {
		line, err := readLine(scanner, output, "Opción / Choice (1-4): ")
		if err != nil {
			return err
		}
		if line == "1" || line == "2" || line == "3" || line == "4" {
			choice = line
			break
		}
		if _, err := fmt.Fprintln(output, "Invalid choice / Opción inválida: 1, 2, 3, 4."); err != nil {
			return err
		}
	}
	for {
		name, firstPrompt := "", ""
		secondPrompt := ""
		// switch define las preguntas; las figuras de dos dimensiones piden otra medida.
		switch choice {
		case "1":
			name, firstPrompt = "Cuadrado / Square", "Lado / Side (m): "
		case "2":
			name, firstPrompt, secondPrompt = "Triángulo / Triangle", "Base (m): ", "Altura perpendicular / Perpendicular height (m): "
		case "3":
			name, firstPrompt = "Círculo / Circle", "Radio / Radius (m): "
		case "4":
			name, firstPrompt, secondPrompt = "Rectángulo / Rectangle", "Ancho / Width (m): ", "Altura / Height (m): "
		}
		first, err := readPositive(scanner, output, firstPrompt)
		if err != nil {
			return err
		}
		second := 0.0
		if secondPrompt != "" {
			second, err = readPositive(scanner, output, secondPrompt)
			if err != nil {
				return err
			}
		}
		area := 0.0
		switch choice {
		case "1":
			area = squareArea(first)
		case "2":
			area = triangleArea(first, second)
		case "3":
			area = circleArea(first)
		case "4":
			area = rectangleArea(first, second)
		}
		// Verificamos también el resultado para detectar límites de float64.
		if math.IsNaN(area) || math.IsInf(area, 0) || area <= 0 {
			if _, err := fmt.Fprintln(output, "Area out of range / Área fuera de rango; enter other dimensions / introduce otras medidas."); err != nil {
				return err
			}
			continue
		}
		_, err = fmt.Fprintf(output, "%s: %.2f m²\n", name, area)
		return err
	}
}
func main() {
	// Un error de entrada/salida termina con código distinto de cero.
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
```

## Practica y enseña

Añade una pregunta para repetir el cálculo y sus pruebas.

Explica el resultado con tus propias palabras, cambia una sola cosa y vuelve a ejecutar. Registra un error real y cómo lo resolviste en la bitácora.

[Índice](../../README.md)
