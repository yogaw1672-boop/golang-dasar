
package main

import "fmt"

func main() {
    angka := 100

    pointer := &angka

    fmt.Println("Nilai angka:", angka)
    fmt.Println("Alamat angka:", pointer)
    fmt.Println("Nilai dari pointer:", *pointer)
}
