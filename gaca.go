package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
)

func main() {
	daftarBuah := []string{"mangga", "jeruk", "apel", "anggur", "alpukat"}

	// Loop utama program (berulang terus jika masuk percabangan else)
	for {
		var pilihan, nominal string

		// 1. Loop validasi input jika user salah memasukkan pilihan
		for {
			fmt.Println("\n=== MINI GAME RANDOME ITEM ===")
			fmt.Println("Pilih nominal:")
			fmt.Println("a.) 100.000")
			fmt.Println("b.) 300.000")
			fmt.Println("c.) 500.000")
			fmt.Print("Masukkan pilihan (a/b/c): ")

			pilihan = ""
			fmt.Scanln(&pilihan)
			pilihan = strings.ToLower(strings.TrimSpace(pilihan))

			if pilihan == "a" {
				nominal = "100.000"
				break
			} else if pilihan == "b" {
				nominal = "300.000"
				break
			} else if pilihan == "c" {
				nominal = "500.000"
				break
			} else {
				fmt.Println("Input salah! Harap masukkan a, b, atau c saja.")
			}
		}

		fmt.Printf("\nKamu memilih: %s\n", nominal)

		// 2. List data integer acak (1 sampai 9) menggunakan looping
		var dataAngka []int
		for i := 0; i < 3; i++ {
			angka := rand.Intn(9) + 1
			dataAngka = append(dataAngka, angka)
		}

		// 3. List data string acak (buah) menggunakan looping
		var dataBuah []string
		for i := 0; i < 3; i++ {
			idx := rand.Intn(len(daftarBuah))
			dataBuah = append(dataBuah, daftarBuah[idx])
		}

		// 4. Gabungkan list integer & string, lalu keluarkan 3 data secara acak
		var gabungan []string
		for _, a := range dataAngka {
			gabungan = append(gabungan, strconv.Itoa(a))
		}
		gabungan = append(gabungan, dataBuah...)

		var hasil []string
		for i := 0; i < 3; i++ {
			idx := rand.Intn(len(gabungan))
			hasil = append(hasil, gabungan[idx])
		}

		fmt.Printf("Hasil acak: %s-%s-%s\n", hasil[0], hasil[1], hasil[2])

		// 5. Percabangan jika 3 data yang keluar sama
		if hasil[0] == hasil[1] && hasil[1] == hasil[2] {
			fmt.Println("GACOR KANG")
			break // keluar dari loop utama karena sudah menang
		} else {
			fmt.Println("main lagi, kali ini menang deh!!")
			// otomatis kembali ke awal loop utama
		}
	}
}