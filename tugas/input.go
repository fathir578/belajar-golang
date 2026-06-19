package main

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func inputInt(scanner *bufio.Scanner, prompt string) int {
	for {
		fmt.Print(prompt)
		scanner.Scan()
		input := strings.TrimSpace(scanner.Text())
		val, err := strconv.Atoi(input)
		if err == nil {
			return val
		}
		fmt.Printf("❌ '%s' bukan angka. Coba lagi.\n", input)
	}
}

func inputString(scanner *bufio.Scanner, prompt string) string {
	for {
		fmt.Print(prompt)
		scanner.Scan()
		s := strings.TrimSpace(scanner.Text())
		if s != "" {
			return s
		}
		fmt.Println("❌ Input tidak boleh kosong.")
	}
}

func inputRange(scanner *bufio.Scanner, prompt string, min, max int) int {
	for {
		val := inputInt(scanner, prompt)
		if val >= min && val <= max {
			return val
		}
		fmt.Printf("❌ Pilih nomor %d sampai %d.\n", min, max)
	}
}
