package main

import "fmt"

func main() {
	//operator aritmatika

	fmt.Println("=====Operator Aritmatika======")
	x := 10
	y := 3

	fmt.Printf("%d + %d = %d\n", x, y, x+y)
	fmt.Printf("%d - %d = %d\n", x, y, x-y)
	fmt.Printf("%d * %d = %d\n", x, y, x*y)
	fmt.Printf("%d %% %d = %d\n", x, y, x%y)
	fmt.Printf("%d / %d = %d\n", x, y, x/y)

	fmt.Println("=====Operator Perbandingan	======")

	a := 5
	b := 10

	fmt.Printf("%d == %d: %t\n", a, b, a == b)
	fmt.Printf("%d != %d: %t\n", a, b, a != b)
	fmt.Printf("%d < %d: %t\n", a, b, a < b)
	fmt.Printf("%d > %d: %t\n", a, b, a > b)
	fmt.Printf("%d <= %d: %t\n", a, b, a <= b)
	fmt.Printf("%d >= %d: %t\n", a, b, a >= b)

	fmt.Println("=====Operator Logika======")

	p := true
	q := false

	fmt.Printf("%t && %t = %t\n", p, q, p && q)
	fmt.Printf("%t || %t = %t\n", p, q, p || q)
	fmt.Printf("!%t = %t\n", p, !p)
}
