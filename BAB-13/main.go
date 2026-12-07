
package main

import "fmt"

type Kendaraan interface {
    Jalan()
}

type Mobil struct {
    Nama string
}

func (m Mobil) Jalan() {
    fmt.Println(m.Nama, "sedang berjalan")
}

type Motor struct {
    Nama string
}

func (m Motor) Jalan() {
    fmt.Println(m.Nama, "sedang berjalan")
}

func main() {
    var kendaraan Kendaraan

    kendaraan = Mobil{Nama: "Toyota"}
    kendaraan.Jalan()

    kendaraan = Motor{Nama: "Honda"}
    kendaraan.Jalan()
}
