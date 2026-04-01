package benchmark

import (
	"fmt"
	"drzewa/tree"
	"drzewa/utils"
	"strings"
	"time"
)

func RunTests() {
	fmt.Println("\n=== TESTY ALGORYTMÓW ===")
	nValues := []int{1000, 5000, 10000, 50000, 100000, 200000, 300000, 400000}

	fmt.Printf("%-10s | %-15s | %-15s | %-15s | %-15s\n", "N", "AVL Tworzenie", "BST Tworzenie", "MAX Wyszukiwanie", "DSW Równoważenie")
	fmt.Println(strings.Repeat("-", 80))

	for _, n := range nValues {
		data := utils.GenerateSortedArray(n)

		// 1. Tworzenie AVL
		start := time.Now()
		_ = tree.BuildAVL(data)
		timeAVLBuild := time.Since(start)

		// 2. Tworzenie zdegenerowanego BST
		start = time.Now()
		rootBST := tree.BuildBST(data)
		timeBSTBuild := time.Since(start)

		// 3. Wyszukiwanie MAX w zdegenerowanym BST
		start = time.Now()
		curr := rootBST
		for curr != nil && curr.Right != nil {
			curr = curr.Right
		}
		timeMaxSearch := time.Since(start)

		// 4. Równoważenie BST (DSW)
		start = time.Now()
		_ = tree.BalanceDSW(rootBST)
		timeDSW := time.Since(start)

		fmt.Printf("%-10d | %-15v | %-15v | %-15v | %-15v\n", n, timeAVLBuild, timeBSTBuild, timeMaxSearch, timeDSW)
	}
	fmt.Println("Wskazówka: Użyj tych danych do wygenerowania wykresów t=f(n) w swoim sprawozdaniu.")
}