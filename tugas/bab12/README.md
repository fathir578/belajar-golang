# Bab 12 — Method

Ringkasan materi: **method** adalah fungsi yang menempel ke suatu tipe data (biasanya `struct`). Dengan method, struct bisa punya "kemampuan" sendiri, mirip OOP tapi dengan gaya khas Golang.

## Tujuan Pembelajaran
- Memahami apa itu method dan bedanya dengan function biasa.
- Membuat method pada sebuah struct.
- Membuat method dengan return value.
- Memahami perbedaan **value receiver** dan **pointer receiver** serta pengaruhnya terhadap data.

## Poin Penting

### Cara mendefinisikan method
```go
func (r ReceiverType) namaMethod() {
    // isi fungsi
}
```
`ReceiverType` adalah tipe yang diberi method, dan `r` adalah receiver (boleh disingkat 1–2 huruf).

### Contoh method sederhana
```go
func (m Mahasiswa) Perkenalan() {
    fmt.Printf("Halo, nama saya %s dan umur saya %d\n", m.Nama, m.Umur)
}
```

### Method dengan return value
```go
func (m Mahasiswa) TahunLahir(tahunSekarang int) int {
    return tahunSekarang - m.Umur
}
```

### Value receiver vs Pointer receiver
| Receiver | Penulisan | Efek |
| --- | --- | --- |
| Value | `func (m Mahasiswa)` | Menerima **salinan**, perubahan tidak permanen |
| Pointer | `func (m *Mahasiswa)` | Menerima **alamat**, perubahan langsung mengubah data asli |

```go
func (m Mahasiswa) UbahNamaBaru(nama string) { m.Nama = nama }  // tidak berubah
func (m *Mahasiswa) UbahNama(nama string)    { m.Nama = nama }  // berubah
```

### Kenapa method penting?
Method bikin struct lebih rapi dan modular — fungsinya nempel langsung ke tipe datanya, bukan fungsi terpisah yang menerima struct sebagai parameter.

## Cara Menjalankan
```bash
go run ./tugas/bab12
```

## Struktur Folder
- `main.go` — kode contoh method (sederhana, return value, value vs pointer receiver).
- `screenshots/` — screenshot hasil `go run ./tugas/bab12`.

Sumber: https://santrikoding.com/belajar-golang-dasar-12-method
