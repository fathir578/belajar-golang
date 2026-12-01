package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	if err := initDatabase(); err != nil {
		log.Fatalf("Database error: %v", err)
	}
	defer DB.Close()

	scanner := bufio.NewScanner(os.Stdin)
	menu := `
=== SELAMAT DATANG DI GAME PETUALANGAN KSATRIA ===
1. Mulai Petualangan
2. Tambah Ksatria
3. Tambah Senjata
4. Keluar
`

	for {
		fmt.Print(menu)
		pilihan := inputInt(scanner, "Masukkan pilihanmu: ")

		switch pilihan {
		case 1:
			mainGame(scanner)
		case 2:
			nama := inputString(scanner, "Masukkan nama ksatria baru: ")
			if err := tambahKsatriaKeDB(nama); err != nil {
				fmt.Printf("❌ Gagal simpan ksatria: %v\n", err)
			} else {
				fmt.Printf("✅ Ksatria %s berhasil disimpan ke Database!\n", nama)
			}
		case 3:
			nama := inputString(scanner, "Masukkan nama senjata baru: ")
			daya := inputInt(scanner, "Masukkan daya serang senjata baru: ")
			if err := tambahSenjataKeDB(nama, daya); err != nil {
				fmt.Printf("❌ Gagal simpan senjata: %v\n", err)
			} else {
				fmt.Printf("✅ Senjata %s berhasil disimpan ke Database!\n", nama)
			}
		case 4:
			fmt.Println("Terima kasih sudah bermain! Sampai jumpa!")
			return
		default:
			fmt.Println("Pilihan tidak valid. Silakan coba lagi.")
		}
	}
}
