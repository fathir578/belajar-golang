package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func initDatabase() error {
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		return fmt.Errorf("DB_DSN environment variable is required")
	}

	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("gagal open db: %w", err)
	}

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("gagal ping db: %w", err)
	}

	DB.SetMaxOpenConns(10)
	DB.SetMaxIdleConns(5)

	queryKsatria := `CREATE TABLE IF NOT EXISTS ksatria (
		id INT AUTO_INCREMENT PRIMARY KEY,
		nama VARCHAR(100) NOT NULL,
		hp INT NOT NULL
	);`
	if _, err = DB.Exec(queryKsatria); err != nil {
		return fmt.Errorf("gagal buat tabel ksatria: %w", err)
	}

	querySenjata := `CREATE TABLE IF NOT EXISTS senjata (
		id INT AUTO_INCREMENT PRIMARY KEY,
		nama VARCHAR(100) NOT NULL,
		daya_serang INT NOT NULL
	);`
	if _, err = DB.Exec(querySenjata); err != nil {
		return fmt.Errorf("gagal buat tabel senjata: %w", err)
	}

	return isiDataAwal()
}

func isiDataAwal() error {
	var countKsatria int
	err := DB.QueryRow("SELECT COUNT(*) FROM ksatria").Scan(&countKsatria)
	if err != nil {
		return fmt.Errorf("gagal count ksatria: %w", err)
	}
	if countKsatria == 0 {
		_, err = DB.Exec("INSERT INTO ksatria (nama, hp) VALUES ('Arthas', 100), ('Lancelot', 120), ('Galahad', 110)")
		if err != nil {
			return fmt.Errorf("gagal insert ksatria awal: %w", err)
		}
	}

	var countSenjata int
	err = DB.QueryRow("SELECT COUNT(*) FROM senjata").Scan(&countSenjata)
	if err != nil {
		return fmt.Errorf("gagal count senjata: %w", err)
	}
	if countSenjata == 0 {
		_, err = DB.Exec("INSERT INTO senjata (nama, daya_serang) VALUES ('Pedang', 15), ('Kapak', 20), ('Tombak', 18)")
		if err != nil {
			return fmt.Errorf("gagal insert senjata awal: %w", err)
		}
	}

	fmt.Println("✅ Berhasil terhubung ke Database MySQL & Tabel Siap!")
	return nil
}

func ambilSemuaKsatria() ([]Ksatria, error) {
	rows, err := DB.Query("SELECT nama, hp FROM ksatria")
	if err != nil {
		return nil, fmt.Errorf("gagal query ksatria: %w", err)
	}
	defer rows.Close()

	var list []Ksatria
	for rows.Next() {
		var k Ksatria
		if err := rows.Scan(&k.Nama, &k.HP); err != nil {
			return nil, fmt.Errorf("gagal scan ksatria: %w", err)
		}
		list = append(list, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterasi ksatria: %w", err)
	}
	return list, nil
}

func ambilSemuaSenjata() ([]Senjata, error) {
	rows, err := DB.Query("SELECT nama, daya_serang FROM senjata")
	if err != nil {
		return nil, fmt.Errorf("gagal query senjata: %w", err)
	}
	defer rows.Close()

	var list []Senjata
	for rows.Next() {
		var s Senjata
		if err := rows.Scan(&s.Nama, &s.DayaSerang); err != nil {
			return nil, fmt.Errorf("gagal scan senjata: %w", err)
		}
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterasi senjata: %w", err)
	}
	return list, nil
}

func tambahKsatriaKeDB(namaBaru string) error {
	_, err := DB.Exec("INSERT INTO ksatria (nama, hp) VALUES (?, 100)", namaBaru)
	if err != nil {
		return fmt.Errorf("gagal simpan ksatria: %w", err)
	}
	log.Printf("Ksatria %s berhasil disimpan", namaBaru)
	return nil
}

func tambahSenjataKeDB(namaSenjata string, dayaSerang int) error {
	_, err := DB.Exec("INSERT INTO senjata (nama, daya_serang) VALUES (?, ?)", namaSenjata, dayaSerang)
	if err != nil {
		return fmt.Errorf("gagal simpan senjata: %w", err)
	}
	log.Printf("Senjata %s berhasil disimpan", namaSenjata)
	return nil
}
