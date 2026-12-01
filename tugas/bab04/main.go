package main

import "fmt"

// Variabel di luar fungsi hanya bisa dideklarasikan dengan var (bukan :=).
var versi = "1.0.0"

func main() {
	// 1. Deklarasi dengan keyword var (dengan tipe eksplisit).
	var nama string = "Golang"
	var umur int = 25
	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)

	// Variabel yang dideklarasikan tanpa nilai awal akan mendapat zero value.
	var status bool
	fmt.Println("Status (zero value):", status)

	// 2. Deklarasi dengan type inference (Go menebak tipe dari nilai).
	var kota = "Jakarta"
	fmt.Println("Kota:", kota)

	// 3. Short declaration (:=), cara paling umum, hanya bisa di dalam fungsi.
	judul := "Belajar Golang"
	nilai := 90
	fmt.Println("Judul:", judul)
	fmt.Println("Nilai:", nilai)

	// 4. Multiple declaration - beberapa variabel sekaligus.
	var a, b, c int = 1, 2, 3
	fmt.Println("a, b, c:", a, b, c)

	// Multiple declaration tanpa menyebut tipe eksplisit.
	x, y, z := "A", "B", "C"
	fmt.Println("x, y, z:", x, y, z)

	// 5. Mengganti nilai variabel.
	// Gunakan = untuk mengganti nilai (bukan :=, karena variabel sudah ada).
	var jumlah int = 10
	fmt.Println("Jumlah awal:", jumlah)
	jumlah = 15
	fmt.Println("Jumlah setelah diubah:", jumlah)

	// 6. Variabel di luar fungsi bisa diakses dari dalam fungsi.
	fmt.Println("Versi:", versi)
}
