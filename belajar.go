package main

import "fmt"

func cekDIskon(harga int) int {
	if harga >= 100000 {
		jumlahDiskon := harga * 20 / 100
		return jumlahDiskon
	} else if harga >= 75000 {
		jumlahDiskon := harga * 20 / 100
		return jumlahDiskon
	} else if harga >= 50000 {
		jumlahDiskon := harga * 10 / 100
		return jumlahDiskon
	} else {
		return 0
	}
}

func main() {
	pembeliKe := 1
	maksimalPembeli := 3
	for pembeliKe <= maksimalPembeli {
		var name string
		fmt.Print("Masukkan nama pembeli: ")
		fmt.Scan(&name)
		var harga int
		fmt.Print("Masukkan total harga pembelian(Rp): ")
		fmt.Scan(&harga)
		fmt.Printf("pelanggan :%s\n", name)
		fmt.Printf("harga awal: Rp%d\n", harga)
		fmt.Printf("potongan harga: Rp%d\n", cekDIskon(harga))
		fmt.Printf("total harga: Rp%d\n", harga-cekDIskon(harga))
		pembeliKe++
	}
	fmt.Println("Terima kasih sudah berbelanja!")
}

// func main() {
// 	bensin := 1
// 	var kapasitas int
// 	fmt.Print("Masukkan kapasitas tangki bensin (liter): ")
// 	fmt.Scan(&kapasitas)

// 	for bensin <= kapasitas {
// 		fmt.Printf("Bensin saat ini: %d liter\n", bensin)
// 		bensin++
// 	}

// 	fmt.Printf("Tangki bensin sudah penuh dengan kapasitas %d liter.\n", kapasitas)
// }

// func tiketBioskop(usia int) string {
// 	if usia <= 5 {
// 		return "Gratis"
// 	} else if usia <= 12 {
// 		return "Rp30.000"
// 	} else {
// 		return "Rp50.000"
// 	}
// }

// func main() {
// 	var name string
// 	fmt.Print("Masukkan nama Anda: ")
// 	fmt.Scan(&name)

// 	var usia int
// 	fmt.Print("Masukkan usia Anda: ")
// 	fmt.Scan(&usia)

// 	fmt.Printf("Halo %s, tiket bioskop Anda: %s\n", name, tiketBioskop(usia))
// }

// }

// func main() {
// 	var nilai int
// 	fmt.Print("Masukkan nilai: ")
// 	fmt.Scan(&nilai)

// 	result := ganjilGenap(nilai)
// 	fmt.Printf("Nilai %d adalah %s.\n", nilai, result)
// }

// func kelulusan(nilai int) bool {
// 	if nilai >= 70 {
// 		return true
// 	} else {
// 		return false
// 	}
// }

// func main() {
// 	var nilai int
// 	fmt.Print("Masukkan nilai: ")
// 	fmt.Scan(&nilai)

// 	var name string
// 	fmt.Print("Masukkan nama: ")
// 	fmt.Scan(&name)

// 	if kelulusan(nilai) {
// 		fmt.Printf("Selamat %s, Anda lulus dengan nilai %d!\n", name, nilai)
// 	} else {
// 		fmt.Printf("Maaf %s, Anda tidak lulus dengan nilai %d.\n", name, nilai)
// 	}
// }
