package main

import (
	"bufio"
	"fmt"
)

func kurangiDarahMonster(darahSekarang, dayaSerang, dayaSerangSenjata int) int {
	total := dayaSerang + dayaSerangSenjata
	if sisa := darahSekarang - total; sisa > 0 {
		return sisa
	}
	return 0
}

func kurangiDarahKsatria(darahSekarang, dayaSerangMonster int) int {
	if sisa := darahSekarang - dayaSerangMonster; sisa > 0 {
		return sisa
	}
	return 0
}

func mainGame(scanner *bufio.Scanner) {
	daftarPlayer, err := ambilSemuaKsatria()
	if err != nil {
		fmt.Printf("❌ Gagal ambil data ksatria: %v\n", err)
		return
	}
	daftarSenjata, err := ambilSemuaSenjata()
	if err != nil {
		fmt.Printf("❌ Gagal ambil data senjata: %v\n", err)
		return
	}

	if len(daftarPlayer) == 0 {
		fmt.Println("❌ Belum ada ksatria. Tambah dulu ya!")
		return
	}
	if len(daftarSenjata) == 0 {
		fmt.Println("❌ Belum ada senjata. Tambah dulu ya!")
		return
	}

	fmt.Println("\n--- PILIH KSATRIA ---")
	for i, v := range daftarPlayer {
		fmt.Printf("%d. %s (HP: %d)\n", i+1, v.Nama, v.HP)
	}
	pilihHero := inputRange(scanner, "Pilih nomor ksatria: ", 1, len(daftarPlayer))

	fmt.Println("\n--- PILIH SENJATA ---")
	for i, v := range daftarSenjata {
		fmt.Printf("%d. %s (Daya Serang: %d)\n", i+1, v.Nama, v.DayaSerang)
	}
	pilihSenjata := inputRange(scanner, "Pilih nomor senjata: ", 1, len(daftarSenjata))

	hero := daftarPlayer[pilihHero-1]
	senjata := daftarSenjata[pilihSenjata-1]
	monster := Monster{HP: MonsterHP, DayaSerang: MonsterAttack}
	heroHP := hero.HP
	ronde := 1

	fmt.Printf("\n=== PETUALANGAN DIMULAI ===\n")
	fmt.Printf("%s masuk ke arena! Menghadapi Monster (Darah: %d)\n", hero.Nama, monster.HP)

	for monster.HP > 0 && heroHP > 0 {
		fmt.Printf("\n-- Ronde %d --\n", ronde)

		attack := inputInt(scanner, "Masukkan besar daya serangmu kali ini: ")

		monster.HP = kurangiDarahMonster(monster.HP, attack, senjata.DayaSerang)
		totalSerang := attack + senjata.DayaSerang
		fmt.Printf("Ksatria %s menyerang dengan %s dengan daya %d!\n", hero.Nama, senjata.Nama, totalSerang)

		if monster.HP <= 0 {
			fmt.Println("🎉 Hebat! Monster berhasil dikalahkan!")
			break
		}

		fmt.Printf("Monster masih hidup! Sisa darah monster: %d\n", monster.HP)
		fmt.Printf("Monster menyerang balik dengan daya %d!\n", monster.DayaSerang)
		heroHP = kurangiDarahKsatria(heroHP, monster.DayaSerang)
		fmt.Printf("Sisa HP %s: %d\n", hero.Nama, heroHP)

		if heroHP <= 0 {
			fmt.Println("💀 Aduh! Ksatria kamu kalah. Game Over!")
		}
		ronde++
	}
}
