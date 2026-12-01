// Setiap program Go yang bisa dijalankan wajib diawali deklarasi package.
// package main menandakan file ini adalah titik awal (entry point) program.
package main

// import dipakai untuk memuat package lain yang dibutuhkan.
// Di sini kita memakai "fmt" untuk keperluan format teks, termasuk mencetak ke layar.
import "fmt"

// func main() adalah fungsi yang pertama kali dijalankan saat program dieksekusi.
// Aturannya: tidak boleh punya parameter dan tidak mengembalikan nilai.
func main() {
	// fmt.Println mencetak teks ke layar lalu menambahkan baris baru di akhir.
	fmt.Println("Hello, World!")
}
