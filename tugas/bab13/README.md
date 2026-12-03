# Bab 13 — Interface

Ringkasan materi: **interface** adalah kumpulan definisi method tanpa implementasi. Struct yang punya method sesuai definisi interface otomatis mengimplementasikannya — tanpa deklarasi eksplisit seperti `implements` di Java.

## Tujuan Pembelajaran
- Memahami apa itu interface sebagai kontrak method.
- Memahami implementasi interface secara **implisit** di Golang.
- Memakai interface untuk **polymorphism**.
- Memakai **interface kosong** (`interface{}` / `any`) dan type assertion/type switch.

## Poin Penting

### Apa itu interface?
Interface hanya berisi daftar method (tanpa isi). Tipe apa pun yang punya method tersebut otomatis memenuhi interface.

```go
type BisaBerjalan interface {
    Jalan()
}
```

### Contoh implementasi implisit
```go
type Manusia struct{ Nama string }
type Robot struct{ Kode string }

func (m Manusia) Jalan() { fmt.Println(m.Nama, "sedang berjalan") }
func (r Robot)  Jalan() { fmt.Println("Robot", r.Kode, "berjalan otomatis") }
```
Karena keduanya punya method `Jalan()`, otomatis mengimplementasikan `BisaBerjalan` — tanpa `implements`.

### Menggunakan interface (polymorphism)
```go
func Gerakkan(b BisaBerjalan) {
    b.Jalan()
}

Gerakkan(Manusia{Nama: "Andi"}) // Andi sedang berjalan
Gerakkan(Robot{Kode: "RX-01"})  // Robot RX-01 berjalan otomatis
```

### Interface kosong (`interface{}`)
Menerima sembarang tipe data (mirip `any` di TypeScript atau `Object` di Java). Untuk mengakses nilai aslinya, pakai **type assertion** atau **type switch**.

```go
func CetakData(data interface{}) {
    fmt.Println(data)
}

func CekTipe(data interface{}) {
    switch v := data.(type) {
    case string:
        fmt.Println("string:", v)
    case int:
        fmt.Println("int:", v)
    }
}
```

### Kenapa interface penting?
Interface bikin program lebih **modular**, **mudah diuji**, dan **fleksibel** menghadapi perubahan. Implementasinya otomatis selama method-nya cocok, tanpa deklarasi tambahan.

## Cara Menjalankan
```bash
go run ./tugas/bab13
```

## Struktur Folder
- `main.go` — kode contoh interface (implementasi implisit, polymorphism, interface kosong, type switch).
- `screenshots/` — screenshot hasil `go run ./tugas/bab13`.

Sumber: https://santrikoding.com/belajar-golang-dasar-13-interface
