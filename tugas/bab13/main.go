package main

import "fmt"

// BisaBerjalan adalah interface: kumpulan definisi method tanpa implementasi.
// Tipe apa pun yang punya method Jalan() otomatis mengimplementasikannya.
type BisaBerjalan interface {
	Jalan()
}

// Manusia punya method Jalan(), jadi otomatis memenuhi interface BisaBerjalan.
type Manusia struct {
	Nama string
}

func (m Manusia) Jalan() {
	fmt.Println(m.Nama, "sedang berjalan")
}

// Robot juga punya method Jalan(), jadi otomatis memenuhi interface BisaBerjalan.
type Robot struct {
	Kode string
}

func (r Robot) Jalan() {
	fmt.Println("Robot", r.Kode, "berjalan otomatis")
}

// Gerakkan menerima parameter bertipe interface, jadi bisa menerima tipe apa pun
// yang mengimplementasikan method Jalan().
func Gerakkan(b BisaBerjalan) {
	b.Jalan()
}

// CetakData menerima interface kosong, artinya bisa menerima sembarang tipe data.
func CetakData(data interface{}) {
	fmt.Println(data)
}

// CekTipe memakai type switch untuk mengakses nilai asli dari interface kosong.
func CekTipe(data interface{}) {
	switch v := data.(type) {
	case string:
		fmt.Println("string:", v)
	case int:
		fmt.Println("int:", v)
	case bool:
		fmt.Println("bool:", v)
	default:
		fmt.Printf("tipe lain: %T\n", v)
	}
}

func main() {
	fmt.Println("=====Contoh Interface======")
	m := Manusia{Nama: "Andi"}
	r := Robot{Kode: "RX-01"}
	Gerakkan(m)
	Gerakkan(r)

	fmt.Println("=====Interface Kosong (interface{})======")
	CetakData("Halo Golang")
	CetakData(2026)
	CetakData(true)

	fmt.Println("=====Type Switch pada Interface Kosong======")
	CekTipe("santrikoding")
	CekTipe(13)
	CekTipe(false)
}
