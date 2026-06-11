package main

import "fmt"

type Ksatria struct {
	Nama string
	HP   int
}

func tambahkesatria(ksatria []Ksatria, namaBaru string) []Ksatria {
	ksatria = append(ksatria, Ksatria{Nama: namaBaru, HP: 100})
	return ksatria
}

func kurangiDarahMonster(darahSekarang int, dayaSerang int) int {
	sisaDarah := darahSekarang - dayaSerang
	if sisaDarah < 0 {
		sisaDarah = 0
	}
	return sisaDarah
}

func kurangiDarahKsatria(darahSekarang int, dayaSerangMonster int) int {
	sisaDarah := darahSekarang - dayaSerangMonster
	if sisaDarah < 0 {
		sisaDarah = 0
	}
	return sisaDarah
}

func main() {
	player := []Ksatria{
		{Nama: "Arthas", HP: 100},
		{Nama: "Lancelot", HP: 120},
		{Nama: "Galahad", HP: 110},
	}
	menu := "=== SELAMAT DATANG DI GAME PETUALANGAN KSATRIA ===\n" +
		"1. Mulai Petualangan\n" +
		"2. tambah ksatria\n" +
		"3. Keluar\n"
	for true {
		fmt.Println(menu)
		var pilihan int
		fmt.Print("Masukkan pilihanmu: ")
		fmt.Scan(&pilihan)
		switch pilihan {
		case 1:
			fmt.Println("Petualangan dimulai!")
			continue
		case 2:
			var namaBaru string
			fmt.Print("Masukkan nama ksatria baru: ")
			fmt.Scan(&namaBaru)
			player := tambahkesatria(player, namaBaru) // Perbaikan: Simpan hasil kembaliannya ke variabel 'player' lagi
			player = tambahkesatria(player, namaBaru)
			fmt.Printf("Nama ksatria berhasil diubah menjadi: %s\n", player[len(player)-1].Nama) // Menampilkan nama ksatria yang baru ditambahkan
		case 3:
			fmt.Println("Terima kasih sudah bermain! Sampai jumpa!")
			return
		default:
			fmt.Println("Pilihan tidak valid. Silakan coba lagi.")
		}

		for {
			player := Ksatria{
				Nama: "Arthas",
				HP:   100,
			}

			attackMonster := 20 // Perbaikan typo
			darahMonster := 100
			ronde := 1

			fmt.Println("\n=== PETUALANGAN DIMULAI ===")
			fmt.Printf("Kamu bertemu Monster! (Darah Monster: %d)\n", darahMonster)

			// PERBAIKAN: Game ronde berjalan selama Ksatria DAN Monster masih hidup
			for darahMonster > 0 && player.HP > 0 {
				fmt.Printf("\n-- Ronde %d --\n", ronde)

				var attackint int
				fmt.Print("Masukkan besar daya serangmu kali ini: ")
				fmt.Scan(&attackint)

				darahMonster = kurangiDarahMonster(darahMonster, attackint)
				fmt.Printf("Ksatria %s menyerang dengan daya %d!\n", player.Nama, attackint)

				if darahMonster <= 0 {
					fmt.Println("Hebat! Monster berhasil dikalahkan!")
					// Karena darahMonster jadi 0, otomatis loop 'for' akan berhenti di ronde berikutnya
				} else {
					fmt.Printf("Monster masih hidup! Sisa darah monster: %d\n", darahMonster)

					// Monster menyerang balik hanya jika dia masih hidup
					fmt.Printf("Monster menyerang balik dengan daya %d!\n", attackMonster)
					player.HP = kurangiDarahKsatria(player.HP, attackMonster)
					fmt.Printf("Sisa HP Ksatria %s: %d\n", player.Nama, player.HP)

					if player.HP <= 0 {
						fmt.Println("Aduh! Ksatria kamu kalah. Game Over!")
						// Karena player.HP jadi 0, otomatis loop 'for' juga akan langsung berhenti
					}
				}

				ronde++
			}

			// Menu konfirmasi bermain lagi
			var konfirmasi string
			for {
				fmt.Print("\nApakah kamu ingin bermain lagi? (ya/tidak): ")
				fmt.Scan(&konfirmasi)
				var err error
				if konfirmasi != "ya" && konfirmasi != "tidak" {
					err = fmt.Errorf("input tidak valid (harap masukkan 'ya' atau 'tidak')")
				}

				if err != nil {
					fmt.Println(err.Error())
					continue
				}
				break
			}

			if konfirmasi == "tidak" {
				break
			}
		}

		fmt.Println("Terima kasih sudah bermain!")
	}
}
