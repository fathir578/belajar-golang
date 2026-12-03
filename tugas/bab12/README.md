# Chapter 12 — Methods

Summary: a **method** is a function attached to a data type (usually a `struct`). With methods, a struct can have its own "capabilities", similar to OOP but in Golang's signature style.

## Learning Objectives
- Understand what a method is and how it differs from a regular function.
- Create a method on a struct.
- Create a method with a return value.
- Understand the difference between **value receiver** and **pointer receiver** and their effect on data.

## Key Points

### How to define a method
```go
func (r ReceiverType) methodName() {
    // function body
}
```
`ReceiverType` is the type the method is attached to, and `r` is the receiver (it can be shortened to 1–2 letters).

### Simple method example
```go
func (m Mahasiswa) Perkenalan() {
    fmt.Printf("Hello, my name is %s and I am %d years old\n", m.Nama, m.Umur)
}
```

### Method with a return value
```go
func (m Mahasiswa) TahunLahir(currentYear int) int {
    return currentYear - m.Umur
}
```

### Value receiver vs Pointer receiver
| Receiver | Syntax | Effect |
| --- | --- | --- |
| Value | `func (m Mahasiswa)` | Receives a **copy**, changes are not permanent |
| Pointer | `func (m *Mahasiswa)` | Receives the **address**, changes directly modify the original data |

```go
func (m Mahasiswa) UbahNamaBaru(name string) { m.Nama = name }  // does not change
func (m *Mahasiswa) UbahNama(name string)    { m.Nama = name }  // changes
```

### Why do methods matter?
Methods make structs cleaner and more modular — the function is attached directly to its data type, instead of a separate function that takes the struct as a parameter.

## How to Run
```bash
go run ./tugas/bab12
```

## Folder Structure
- `main.go` — method example code (simple, return value, value vs pointer receiver).
- `screenshots/` — screenshot of the `go run ./tugas/bab12` output.

Source: https://santrikoding.com/belajar-golang-dasar-12-method
