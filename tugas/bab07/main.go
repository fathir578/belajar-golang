package main

import "fmt"

func main() {
	fmt.Println("=====control flow(if, switch, loop)======")
	// 1. Control Flow - If Statement
	fmt.Println("=====If Statement======")
	nilai := 85

	if nilai >= 90 {
		fmt.Println("Grade: A")
	} else if nilai >= 80 {
		fmt.Println("Grade: B")
	} else if nilai >= 70 {
		fmt.Println("Grade: C")
	}

	//2. Control Flow - Switch Statement
	fmt.Println("=====Switch Statement======")
	hari := "Rabu"

	switch hari {
	case "Senin":
		fmt.Println("Hari ini adalah Senin")
	case "Selasa":
		fmt.Println("Hari ini adalah Selasa")
	case "Rabu":
		fmt.Println("Hari ini adalah Rabu")
	default:
		fmt.Println("Hari tidak diketahui")
	}

	//3. Control Flow - Looping (For Loop)
	fmt.Println("=====For Loop======")
	for i := 1; i <= 5; i++ {
		fmt.Printf("Perulangan ke-%d\n", i)
	}
}
