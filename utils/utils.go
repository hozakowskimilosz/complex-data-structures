package utils

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func GenerateSortedArray(n int) []int {
	arr := make([]int, n)
	for i := 0; i < n; i++ {
		arr[i] = i + 1
	}
	return arr
}

func ReadInt(scanner *bufio.Scanner, prompt string) int {
	for {
		fmt.Print(prompt)
		scanner.Scan()
		input := strings.TrimSpace(scanner.Text())
		val, err := strconv.Atoi(input)
		if err == nil {
			return val
		}
		fmt.Println("Błąd: Wprowadź poprawną liczbę całkowitą.")
	}
}