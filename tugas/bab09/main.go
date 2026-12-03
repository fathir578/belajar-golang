package main

import "fmt"

func main() {
	fmt.Println("=====pointer======")

	//1.mengambil alamat variabel
	fmt.Println("=====mengambil alamat variabel======")
	var a int = 10
	var b *int = &a // pointer b menyimpan alamat variabel a

	fmt.Println("Alamat variabel a:", &a)
	fmt.Println("Alamat variabel b:", b)

	//2.mengakses nilai melalui pointer
	fmt.Println("=====mengakses nilai melalui pointer======")
	var c int = 20
	var d *int = &c // pointer d menyimpan alamat variabel c

	fmt.Println("Nilai variabel c:", c)
	fmt.Println("Nilai melalui pointer d:", *d) // mengakses nilai melalui pointer

	//3.mengubah nilai melalui pointer
	fmt.Println("=====mengubah nilai melalui pointer======")
	var e int = 30
	var f *int = &e // pointer f menyimpan alamat variabel e

	fmt.Println("Nilai sebelum diubah:", e)
	*f = 50 // mengubah nilai melalui pointer
	fmt.Println("Nilai setelah diubah:", e)
}
