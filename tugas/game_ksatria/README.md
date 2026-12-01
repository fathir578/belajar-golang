# Game Ksatria (RPG CLI)

Game RPG terminal sederhana berbasis Go + MySQL. Pemain bisa memilih ksatria & senjata, lalu bertarung melawan monster secara bergiliran.

## Fitur
- Tambah/list ksatria dan senjata (tersimpan di MySQL)
- Pilih ksatria & senjata sebelum bertarung
- Pertarungan ronde-per-ronde melawan monster

## Struktur File
- `main.go` - menu utama & entry point
- `db.go` - koneksi DB, migrasi tabel, query CRUD
- `game.go` - logika pertarungan
- `input.go` - helper input terminal
- `models.go` - struct/model data

## Prasyarat
- Go terpasang
- MySQL berjalan
- Environment variable `DB_DSN` terisi

## Konfigurasi

Salin contoh env, isi DSN lokalmu (jangan commit kredensial asli):

```bash
cp tugas/game_ksatria/run.sh.example tugas/game_ksatria/run.sh
# edit run.sh, isi DB_DSN
```

Atau export langsung:

```bash
export DB_DSN='user:password@tcp(127.0.0.1:3306)/game_rpg?parseTime=true'
```

## Cara Menjalankan

```bash
DB_DSN='user:password@tcp(127.0.0.1:3306)/game_rpg?parseTime=true' go run ./tugas/game_ksatria
```

> `run.sh` sengaja tidak di-commit karena bisa berisi kredensial lokal.
