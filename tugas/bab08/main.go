package main

import "fmt"

func main() {
	// function
	fmt.Println("=====Function======")
	// 1. Function tanpa parameter dan tanpa return value.
	fmt.Println("=====Function tanpa parameter dan return value======")
	sapa()

	// 2. Function dengan parameter dan tanpa return value.
	fmt.Println("=====Function dengan parameter dan tanpa return value======")
	salam("Selamat Pagi")

	// 3. Function dengan parameter dan return value.
	fmt.Println("=====Function dengan parameter dan return value======")
	hasil := tambah(5, 10)
	fmt.Println("Hasil penjumlahan:", hasil)

	// 4. Function dengan multiple return values.
	fmt.Println("=====Function dengan multiple return values======")
	luas, keliling := hitungPersegiPanjang(5, 10)
	fmt.Println("Luas:", luas)
	fmt.Println("Keliling:", keliling)

	// 5. Function dengan variadic parameters.
	fmt.Println("=====Function dengan variadic parameters======")
	total := hitungTotal(10, 20, 30, 40, 50)
	fmt.Println("Total:", total)
}

// Function tanpa parameter dan tanpa return value.
func sapa() {
	fmt.Println("Halo! Selamat datang di program ini.")
}

// Function dengan parameter dan tanpa return value.
func salam(pesan string) {
	fmt.Println(pesan)
}

// Function dengan parameter dan return value.
func tambah(a int, b int) int {
	return a + b
}

// Function dengan multiple return values.
func hitungPersegiPanjang(panjang int, lebar int) (int, int) {
	luas := panjang * lebar
	keliling := 2 * (panjang + lebar)
	return luas, keliling
}

// Function dengan variadic parameters.
func hitungTotal(angka ...int) int {
	total := 0
	for _, nilai := range angka {
		total += nilai
	}
	return total
}
