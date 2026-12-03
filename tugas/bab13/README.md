# Chapter 13 — Interfaces

Summary: an **interface** is a set of method definitions without implementations. Any struct that has methods matching the interface definition automatically implements it — without an explicit declaration like `implements` in Java.

## Learning Objectives
- Understand what an interface is as a method contract.
- Understand **implicit** interface implementation in Golang.
- Use interfaces for **polymorphism**.
- Use the **empty interface** (`interface{}` / `any`) and type assertion/type switch.

## Key Points

### What is an interface?
An interface only contains a list of methods (without bodies). Any type that has those methods automatically satisfies the interface.

```go
type BisaBerjalan interface {
    Jalan()
}
```

### Implicit implementation example
```go
type Manusia struct{ Nama string }
type Robot struct{ Kode string }

func (m Manusia) Jalan() { fmt.Println(m.Nama, "is walking") }
func (r Robot)  Jalan() { fmt.Println("Robot", r.Kode, "walks automatically") }
```
Because both have the `Jalan()` method, they automatically implement `BisaBerjalan` — no `implements` needed.

### Using interfaces (polymorphism)
```go
func Gerakkan(b BisaBerjalan) {
    b.Jalan()
}

Gerakkan(Manusia{Nama: "Andi"}) // Andi is walking
Gerakkan(Robot{Kode: "RX-01"})  // Robot RX-01 walks automatically
```

### Empty interface (`interface{}`)
Accepts any data type (similar to `any` in TypeScript or `Object` in Java). To access the actual value, use a **type assertion** or **type switch**.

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

### Why do interfaces matter?
Interfaces make programs more **modular**, **easy to test**, and **flexible** in the face of change. Implementation is automatic as long as the methods match, with no additional declarations.

## How to Run
```bash
go run ./tugas/bab13
```

## Folder Structure
- `main.go` — interface example code (implicit implementation, polymorphism, empty interface, type switch).
- `screenshots/` — screenshot of the `go run ./tugas/bab13` output.

Source: https://santrikoding.com/belajar-golang-dasar-13-interface
