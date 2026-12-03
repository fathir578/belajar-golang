package bab07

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
}
