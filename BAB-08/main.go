
package main

import "fmt"

func salam() {
    fmt.Println("Selamat belajar Golang!")
}

func sapa(nama string) {
    fmt.Println("Halo", nama)
}

func main() {
    salam()
    sapa("Wahyu")
    sapa("Yoga")
}
