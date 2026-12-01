package main

import "fmt"

func main() {
	// 1. Deklarasi konstanta dengan keyword const.
	// Nilai konstanta tidak bisa diubah setelah dideklarasikan.
	const phi = 3.14
	const aplikasi = "Belajar Golang"
	fmt.Println("Phi:", phi)
	fmt.Println("Aplikasi:", aplikasi)

	// 2. Konstanta tanpa tipe (untyped) - tipe disesuaikan saat digunakan.
	const angka = 10
	fmt.Println("Angka (untyped):", angka)

	// 3. Konstanta dengan tipe tertentu (typed).
	const umur int = 25
	fmt.Println("Umur (typed int):", umur)

	// 4. Grup konstanta - deklarasi beberapa konstanta dalam satu blok.
	const (
		satu = 1
		dua  = 2
		tiga = 3
	)
	fmt.Println("Grup konstanta:", satu, dua, tiga)

	// 5. Keyword iota untuk nilai berurutan otomatis.
	// iota dimulai dari 0 dan bertambah 1 di setiap baris.
	const (
		A = iota // 0
		B        // 1
		C        // 2
	)
	fmt.Println("iota A, B, C:", A, B, C)
}
