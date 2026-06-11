package main

import "fmt"

// Fungsi ini menerima slice lama dan nama buah baru, lalu mengembalikan slice baru
func tambahBuah(daftarBuah []string, namaBaru string) []string {
	daftarBuah = append(daftarBuah, namaBaru)
	return daftarBuah
}

func main() {
	// 1. Buat slice-nya di sini agar datanya awet di memori selama game jalan
	buah := []string{"apel", "jeruk", "mangga"}

	// Kita buat perulangan 2 kali biar kelihatan efek "mengingatnya"
	for i := 1; i <= 2; i++ {
		var namaBuah string
		fmt.Printf("\n[Input ke-%d] Masukkan nama buah: ", i)
		fmt.Scan(&namaBuah)

		// 2. Kirim slice 'buah' ke fungsi, dan tampung hasil kembaliannya ke variabel 'buah' lagi
		buah = tambahBuah(buah, namaBuah)

		fmt.Printf("Buah %s berhasil ditambahkan!\n", namaBuah)
		fmt.Printf("Daftar buah sekarang: %v\n", buah)
	}
}
