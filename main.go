package main

import (
	"bufio"
	"fmt"
	"os"

	"drzewa/benchmark"
	"drzewa/tree"
	"drzewa/utils"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	var arr []int
	var rootAVL *tree.Node
	var rootBST *tree.Node

	for {
		fmt.Println("\n=== MENU GŁÓWNE ===")
		fmt.Println("1. Wprowadź dane z klawiatury (max 10 elementów)")
		fmt.Println("2. Wygeneruj dane automatycznie (posortowane)")
		fmt.Println("3. Zbuduj i wyświetl drzewa (AVL i BST)")
		fmt.Println("4. Wyszukaj element MIN i MAX (z wypisaniem ścieżki)")
		fmt.Println("5. Usuń wybrane elementy z drzew")
		fmt.Println("6. Wypisz elementy (In-Order i Pre-Order)")
		fmt.Println("7. Zrównoważ drzewo BST (Algorytm DSW)")
		fmt.Println("8. Usuń całe drzewa (Post-Order)")
		fmt.Println("9. Przeprowadź testy algorytmów")
		fmt.Println("0. Wyjście")

		choice := utils.ReadInt(scanner, "Wybierz opcję: ")

		switch choice {
		case 1:
			n := utils.ReadInt(scanner, "Podaj liczbę elementów (n <= 10): ")
			if n > 10 || n <= 0 {
				fmt.Println("Błąd: n musi być z zakresu 1-10.")
				continue
			}
			arr = make([]int, n)
			for i := 0; i < n; i++ {
				arr[i] = utils.ReadInt(scanner, fmt.Sprintf("Element %d: ", i+1))
			}
			fmt.Println("Dane wczytane pomyślnie.")
		case 2:
			n := utils.ReadInt(scanner, "Podaj liczbę elementów do wygenerowania: ")
			arr = utils.GenerateSortedArray(n)
			fmt.Println("Dane wygenerowane pomyślnie.")
		case 3:
			if len(arr) == 0 {
				fmt.Println("Najpierw wczytaj lub wygeneruj dane (Opcja 1 lub 2).")
				continue
			}
			rootAVL = tree.BuildAVL(arr)
			rootBST = tree.BuildBST(arr)
			fmt.Printf("Zbudowano drzewa z elementów: %v\n", arr)
			fmt.Printf("Wysokość AVL: %d | Wysokość BST: %d\n", tree.GetHeight(rootAVL), tree.GetHeight(rootBST))
			fmt.Println("\nStruktura AVL:")
			tree.PrintTreeVisual(rootAVL, "", false)
			if len(arr) <= 20 {
				fmt.Println("\nStruktura BST:")
				tree.PrintTreeVisual(rootBST, "", false)
			}
		case 4:
			if rootAVL == nil || rootBST == nil {
				fmt.Println("Najpierw zbuduj drzewa (Opcja 3).")
				continue
			}
			fmt.Println("\n--- Szukanie w AVL ---")
			tree.FindMinPath(rootAVL)
			tree.FindMaxPath(rootAVL)
			fmt.Println("\n--- Szukanie w BST ---")
			tree.FindMinPath(rootBST)
			tree.FindMaxPath(rootBST)
		case 5:
			if rootAVL == nil {
				fmt.Println("Brak drzew do modyfikacji.")
				continue
			}
			count := utils.ReadInt(scanner, "Ile węzłów chcesz usunąć?: ")
			for i := 0; i < count; i++ {
				key := utils.ReadInt(scanner, fmt.Sprintf("Podaj klucz do usunięcia (%d/%d): ", i+1, count))
				rootAVL = tree.DeleteNode(rootAVL, key)
				rootBST = tree.DeleteNode(rootBST, key)
			}
			fmt.Println("Elementy usunięte. Aktualna struktura AVL:")
			tree.PrintTreeVisual(rootAVL, "", false)
		case 6:
			fmt.Println("\nAVL In-Order:")
			tree.PrintInOrder(rootAVL)
			fmt.Println("\nAVL Pre-Order:")
			tree.PrintPreOrder(rootAVL)
			fmt.Println("\n\nBST In-Order:")
			tree.PrintInOrder(rootBST)
			fmt.Println("\nBST Pre-Order:")
			tree.PrintPreOrder(rootBST)
			fmt.Println()
		case 7:
			if rootBST == nil {
				fmt.Println("Brak drzewa BST do zrównoważenia.")
				continue
			}
			rootBST = tree.BalanceDSW(rootBST)
			fmt.Println("Drzewo BST zostało zrównoważone algorytmem DSW.")
			if len(arr) <= 20 {
				tree.PrintTreeVisual(rootBST, "", false)
			}
		case 8:
			fmt.Println("Usuwanie AVL (Post-Order):")
			rootAVL = tree.DeleteTreePostOrder(rootAVL)
			fmt.Println("Usuwanie BST (Post-Order):")
			rootBST = tree.DeleteTreePostOrder(rootBST)
		case 9:
			benchmark.RunTests()
		case 0:
			fmt.Println("Koniec programu.")
			os.Exit(0)
		default:
			fmt.Println("Nieznana opcja.")
		}
	}
}