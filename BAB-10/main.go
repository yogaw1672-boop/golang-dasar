
package main

import "fmt"

func main() {
    // ARRAY
    buah := [3]string{"Apel", "Jeruk", "Mangga"}
    fmt.Println("Array:", buah)

    // SLICE
    makanan := []string{"Nasi Goreng", "Bakso"}
    makanan = append(makanan, "Mie Ayam")
    fmt.Println("Slice:", makanan)

    // MAP
    siswa := map[string]int{
        "Wahyu": 15,
        "Yoga": 16,
    }
    fmt.Println("Map:", siswa)
    fmt.Println("Umur Wahyu:", siswa["Wahyu"])
}
