
package main

import "fmt"

type Siswa struct {
    Nama    string
    Umur    int
    Jurusan string
}

func main() {
    siswa1 := Siswa{
        Nama:    "Wahyu",
        Umur:    15,
        Jurusan: "RPL",
    }

    siswa2 := Siswa{
        Nama:    "Yoga",
        Umur:    16,
        Jurusan: "TKJ",
    }

    fmt.Println(siswa1)
    fmt.Println(siswa2)
}
