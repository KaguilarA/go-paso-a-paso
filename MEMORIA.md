# Memoria, garbage collector y limpieza

[Español](MEMORIA.md) · [English](MEMORY.en.md)

## Qué queremos enseñar

Distinguir tres cosas: dejar de usar un valor, recuperar su memoria y cerrar sus recursos externos. Un archivo abierto, una conexión o una suscripción no se resuelven necesariamente al recoger el objeto que los representa.

## Quién administra la memoria

El runtime de la implementación estándar de Go incluye un GC trazador. Sigue referencias alcanzables para distinguir objetos vivos de memoria recuperable. Salir de una función no obliga a devolver inmediatamente toda la memoria al sistema operativo.

## Cómo limpiar correctamente

Cierra archivos, conexiones y respuestas HTTP de forma explícita, normalmente con defer después de comprobar el error. Un defer dentro de un bucle se ejecuta al terminar la función: usa una función auxiliar si necesitas cerrar en cada iteración.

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

El fragmento ilustra la idea; si muestra una función o un método, debe colocarse en el contexto y con los imports del lenguaje. Consulta las lecciones de recursos para ejemplos completos.

## Qué puede salir mal

Un slice pequeño puede retener un array grande. Poner una referencia en nil no libera el objeto si quedan otros aliases. clear(slice) pone elementos a cero pero no elimina por sí solo el array subyacente. No uses runtime.GC como rutina de limpieza.

## Ejercicio para enseñar

Dibuja quién conserva cada referencia y quién posee cada recurso. Agrega un alias, una salida temprana o una excepción y explica qué se libera, cuándo y qué puede seguir vivo. Distingue los bytes lógicos, la capacidad reservada y la memoria que muestra el sistema operativo: no siempre bajan al mismo tiempo. No uses sleeps ni una llamada forzada al GC para demostrar una garantía inexistente.

## Referencias

[GC de Go](https://go.dev/doc/gc-guide) · [defer](https://go.dev/tour/flowcontrol/12)

[README](README.md)
