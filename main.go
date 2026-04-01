package main

import (
	"fmt"
)

type Node struct {
	Value  int
	Height int
	Left   *Node
	Right  *Node
}

// Funkcja do pobierania wysokości węzła
func height(n *Node) int {
	if n == nil {
		return 0
	}
	return n.Height
}

// Funkcja pomocnicza do zwracania większej z dwóch wartości
func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Główna funkcja budująca drzewo AVL metodą połowienia (data musi być posortowana)
func buildAVL(data []int) *Node {
	if len(data) == 0 {
		return nil
	}

	mid := len(data) / 2

	root := &Node{
		Value: data[mid],
	}

	root.Left = buildAVL(data[:mid])
	
	root.Right = buildAVL(data[mid+1:])

	root.Height = 1 + max(height(root.Left), height(root.Right))

	return root
}

func printTree(n *Node, prefix string, isLeft bool) {
	if n != nil {
		fmt.Printf("%s", prefix)
		if isLeft {
			fmt.Printf("├── ")
			prefix += "│   "
		} else {
			fmt.Printf("└── ")
			prefix += "    "
		}
		fmt.Printf("%d (Wysokość: %d)\n", n.Value, n.Height)

		printTree(n.Left, prefix, true)
		printTree(n.Right, prefix, false)
	}
}

func main() {
	sortedData := []int{10, 20, 30, 40, 50, 60, 70, 80, 90}
	
	fmt.Printf("Budowanie drzewa z posortowanej tablicy: %v\n\n", sortedData)
	
	root := buildAVL(sortedData)
	
	fmt.Println("Struktura drzewa AVL (korzeń na samej górze):")
	printTree(root, "", false)
}