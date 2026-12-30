package main

import "fmt"

func main() {
    var jenisPc, ulang string
    var durasi int
    var angka float64
    var kodeTier byte
    var isVIP bool
    var tarifPerjam, total float64

    ulang = "y"

    for ulang == "y" || ulang == "Y" {
        tarifPerjam = 0
        total = 0

        for {
            fmt.Print("Masukkan jenis PC (reguler/vip): ")
            fmt.Scan(&jenisPc)

            if jenisPc == "reguler" || jenisPc == "REGULER" {
                kodeTier = 'R'
                isVIP = false
                tarifPerjam = 5500.0
                break
            } else if jenisPc == "vip" || jenisPc == "VIP" {
                kodeTier = 'V'
                isVIP = true
                tarifPerjam = 8500.0
                break
            } else {
                fmt.Println("Jenis PC tidak valid! Masukkan 'reguler' atau 'vip'.")
            }
        }

        for {
            angka = 0
            fmt.Print("Masukkan durasi (jam, 1-24): ")
            fmt.Scan(&angka)
            durasi = int(angka)

            if durasi > 0 && durasi <= 24 && float64(durasi) == angka {
                break
            }
            fmt.Println("Durasi harus bilangan bulat 1 sampai 24!")
        }

        total = float64(durasi) * tarifPerjam

        fmt.Println("==========================================")
        fmt.Println("             SLIP BILLING WARNET          ")
        fmt.Println("==========================================")
        fmt.Printf("Kode Tier      : %c\n", kodeTier)
        fmt.Printf("Jenis PC       : %s\n", jenisPc)
        fmt.Printf("Status VIP     : %t\n", isVIP)
        fmt.Println("------------------------------------------")
        fmt.Printf("Tarif / Jam    : Rp %.0f\n", tarifPerjam)
        fmt.Printf("Durasi         : %d jam\n", durasi)
        fmt.Println("------------------------------------------")
        fmt.Printf("TOTAL BIAYA    : Rp %.0f\n", total)
        fmt.Println("==========================================")

        for {
            fmt.Print("\nHitung lagi? (y/n): ")
            fmt.Scan(&ulang)

            if ulang == "y" || ulang == "Y" || ulang == "n" || ulang == "N" {
                break
            }
            fmt.Println("Input tidak valid! Masukkan hanya 'y' atau 'n'.")
        }
    }

    fmt.Println("Program selesai")
}
