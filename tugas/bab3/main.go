package main

import "fmt"

func main() {
	// 1. Tipe Data Angka - Integer
	// Integer dipakai untuk menyimpan bilangan bulat (positif/negatif).
	var usia int = 25
	fmt.Println("Usia:", usia)

	// 2. Tipe Data Angka - Float
	// Float dipakai untuk menyimpan bilangan desimal.
	var tinggi float32 = 175.5
	fmt.Println("Tinggi:", tinggi)

	// 3. Tipe Data String
	// String dipakai untuk menyimpan teks.
	var nama string = "Golang"
	fmt.Println("Nama:", nama)

	// String multi-baris bisa ditulis pakai backtick (`).
	pesan := `Halo,
Ini adalah teks
dengan banyak baris.`
	fmt.Println("Pesan:", pesan)

	// 4. Tipe Data Boolean
	// Boolean hanya punya dua nilai: true atau false.
	var aktif bool = true
	fmt.Println("Aktif:", aktif)

	// 5. Deklarasi tanpa tipe eksplisit (type inference / short declaration)
	// Go akan menebak tipe data dari nilai yang diberikan.
	kota := "Jakarta"
	umur := 20
	lulus := true
	fmt.Println("Kota:", kota)
	fmt.Println("Umur:", umur)
	fmt.Println("Lulus:", lulus)

	// 6. Zero Value
	// Variabel yang dideklarasikan tanpa nilai awal akan punya zero value.
	var angka int
	var desimal float64
	var benar bool
	var teks string
	fmt.Println("Zero value int:", angka)
	fmt.Println("Zero value float64:", desimal)
	fmt.Println("Zero value bool:", benar)
	fmt.Println("Zero value string:", teks)

	// 7. Konversi Tipe Data
	// Go tidak melakukan konversi otomatis, jadi harus eksplisit.
	var x int = 10
	var y float64 = float64(x)
	fmt.Println("x (int):", x)
	fmt.Println("y (float64):", y)
}
