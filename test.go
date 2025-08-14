
package main

import "fmt"

func swap(a, b int) (int, int) {
    return b, a
}

func main() {
    x, y := 1, 2
    x, y = swap(x, y)
    fmt.Println("swapped:", x, y)

    // pointer example
    p := &x
    *p = 42
    fmt.Println("x after pointer change:", x)
}
