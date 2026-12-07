
package main

import "fmt"

func main() {
    // IF ELSE
    nilai := 80

    if nilai >= 75 {
        fmt.Println("Lulus")
    } else {
        fmt.Println("Tidak Lulus")
    }

    // SWITCH
    hari := 1

    switch hari {
    case 1:
        fmt.Println("Senin")
    case 2:
        fmt.Println("Selasa")
    case 3:
        fmt.Println("Rabu")
    default:
        fmt.Println("Hari tidak ditemukan")
    }

    // FOR LOOP
    for i := 1; i <= 5; i++ {
        fmt.Println(i)
    }
}
