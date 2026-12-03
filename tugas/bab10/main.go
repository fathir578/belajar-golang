package main

import "fmt"

func main() {
	fmt.Println("=====Array, Slice, dan Map======")

	//1. Array
	fmt.Println("=====Array======")
	var arr [5]int = [5]int{1, 2, 3, 4, 5}
	fmt.Println("Array:", arr)

	//2. Slice
	fmt.Println("=====Slice======")
	slice := []int{10, 20, 30, 40, 50}
	fmt.Println("Slice:", slice)

	//3. Map
	fmt.Println("=====Map======")
	m := make(map[string]int)
	m["satu"] = 1
	m["dua"] = 2
	m["tiga"] = 3
	fmt.Println("Map:", m)
}
