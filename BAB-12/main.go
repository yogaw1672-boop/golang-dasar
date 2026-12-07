
package main

import "fmt"

type Siswa struct {
    Nama string
    Umur int
}

func (s Siswa) Perkenalan() {
    fmt.Println("Nama:", s.Nama)
    fmt.Println("Umur:", s.Umur)
}

func (s Siswa) Belajar() {
    fmt.Println(s.Nama, "sedang belajar Golang")
}

func main() {
    siswa1 := Siswa{
        Nama: "Wahyu",
        Umur: 15,
    }

    siswa1.Perkenalan()
    siswa1.Belajar()
}
