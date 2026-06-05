package main

import "fmt"

type Ksatria struct {
	Nama string
	HP   int
}

func kurangiDarahMonster(darahSekarang int, dayaSerang int) int {
	sisaDarah := darahSekarang - dayaSerang
	if sisaDarah < 0 {
		sisaDarah = 0
	}
	return sisaDarah
}

func main() {
	// 1. Bungkus seluruh game dengan perulangan 'for' tanpa kondisi (artinya loop selamanya sampai di-stop)
	for {
		player := Ksatria{
			Nama: "Arthas",
			HP:   100,
		}

		darahMonster := 100
		ronde := 1

		fmt.Println("\n=== PETUALANGAN DIMULAI ===")
		fmt.Printf("Kamu bertemu Monster! (Darah Monster: %d)\n", darahMonster)

		for darahMonster > 0 {
			fmt.Printf("\n-- Ronde %d --\n", ronde)

			var attackint int
			fmt.Print("Masukkan besar daya serangmu kali ini: ")
			fmt.Scan(&attackint)

			darahMonster = kurangiDarahMonster(darahMonster, attackint)

			fmt.Printf("Ksatria %s menyerang dengan daya %d!\n", player.Nama, attackint)

			if darahMonster <= 0 {
				fmt.Println("Hebat! Monster berhasil dikalahkan!")
			} else {
				fmt.Printf("Monster masih hidup! Sisa darah monster: %d\n", darahMonster)
			}

			ronde++
		}

		// 2. PINDAHKAN KODE INI KE DALAM func main (setelah perulangan monster selesai)
		var konfirmasi string
		fmt.Print("\nApakah kamu ingin bermain lagi? (ya/tidak): ")
		fmt.Scan(&konfirmasi)

		// 3. Jika user tidak mengetik "ya", kita gunakan 'break' untuk keluar dari loop utama
		if konfirmasi != "ya" {
			break
		}
	}

	// Teks ini akan muncul jika user mengetik "tidak" (keluar dari loop besar)
	fmt.Println("\n=== GAME SELESAI ===")
	fmt.Println("Terima kasih sudah bermain!")
}
