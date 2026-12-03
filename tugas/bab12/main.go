package main

import "fmt"

// Mahasiswa adalah struct yang akan kita beri "kemampuan" lewat method.
type Mahasiswa struct {
	Nama string
	Umur int
}

// Method sederhana: menempel ke struct Mahasiswa (value receiver).
func (m Mahasiswa) Perkenalan() {
	fmt.Printf("Halo, nama saya %s dan umur saya %d\n", m.Nama, m.Umur)
}

// Method dengan return value: mengembalikan tahun lahir.
func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
	return tahunSekarang - m.Umur
}

// Value receiver: menerima salinan struct, jadi perubahan tidak permanen.
func (m Mahasiswa) UbahNamaBaru(nama string) {
	m.Nama = nama
}

// Pointer receiver: menerima alamat struct, jadi data asli ikut berubah.
func (m *Mahasiswa) UbahNama(nama string) {
	m.Nama = nama
}

func main() {
	fmt.Println("=====Method Sederhana======")
	mhs := Mahasiswa{Nama: "Adit", Umur: 21}
	mhs.Perkenalan()

	fmt.Println("=====Method dengan Return Value======")
	tahun := mhs.TahunLahir(2026)
	fmt.Printf("%s lahir pada tahun %d\n", mhs.Nama, tahun)

	fmt.Println("=====Value Receiver (copy)======")
	mhs.UbahNamaBaru("Rudi")
	fmt.Printf("Setelah UbahNamaBaru -> %s (tidak berubah, karena hanya salinan)\n", mhs.Nama)

	fmt.Println("=====Pointer Receiver (langsung ubah)======")
	mhs.UbahNama("Santi")
	fmt.Printf("Setelah UbahNama -> %s (berubah, karena mengubah data asli)\n", mhs.Nama)

	fmt.Println("=====Struct jadi lebih rapi======")
	mhs.Umur = 22
	mhs.Perkenalan()
}
