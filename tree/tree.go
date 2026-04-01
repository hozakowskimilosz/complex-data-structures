package tree

import (
	"fmt"
	"math"
)

type Node struct {
	Value  int
	Height int
	Left   *Node
	Right  *Node
}

// --- FUNKCJE WEWNĘTRZNE (nieeksportowane) ---
func height(n *Node) int {
	if n == nil {
		return 0
	}
	return n.Height
}

func updateHeight(n *Node) {
	if n != nil {
		n.Height = 1 + max(height(n.Left), height(n.Right))
	}
}

// --- BUDOWANIE DRZEW ---

func BuildAVL(data []int) *Node {
	if len(data) == 0 {
		return nil
	}
	mid := len(data) / 2
	root := &Node{Value: data[mid]}
	root.Left = BuildAVL(data[:mid])
	root.Right = BuildAVL(data[mid+1:])
	root.Height = 1 + max(height(root.Left), height(root.Right))
	return root
}

func InsertBST(root *Node, val int) *Node {
	if root == nil {
		return &Node{Value: val, Height: 1}
	}
	if val < root.Value {
		root.Left = InsertBST(root.Left, val)
	} else if val > root.Value {
		root.Right = InsertBST(root.Right, val)
	}
	updateHeight(root)
	return root
}

func BuildBST(data []int) *Node {
	var root *Node
	for _, val := range data {
		root = InsertBST(root, val)
	}
	return root
}

// --- OPERACJE ---

func FindMinPath(root *Node) {
	if root == nil {
		fmt.Println("Drzewo jest puste.")
		return
	}
	fmt.Print("Ścieżka wyszukiwania MIN: ")
	curr := root
	for curr != nil {
		fmt.Printf("%d ", curr.Value)
		if curr.Left == nil {
			fmt.Printf("\nZnalezione minimum: %d\n", curr.Value)
			break
		}
		curr = curr.Left
	}
}

func FindMaxPath(root *Node) {
	if root == nil {
		fmt.Println("Drzewo jest puste.")
		return
	}
	fmt.Print("Ścieżka wyszukiwania MAX: ")
	curr := root
	for curr != nil {
		fmt.Printf("%d ", curr.Value)
		if curr.Right == nil {
			fmt.Printf("\nZnalezione maksimum: %d\n", curr.Value)
			break
		}
		curr = curr.Right
	}
}

func DeleteNode(root *Node, key int) *Node {
	if root == nil {
		return nil
	}
	if key < root.Value {
		root.Left = DeleteNode(root.Left, key)
	} else if key > root.Value {
		root.Right = DeleteNode(root.Right, key)
	} else {
		if root.Left == nil {
			return root.Right
		} else if root.Right == nil {
			return root.Left
		}
		temp := root.Right
		for temp.Left != nil {
			temp = temp.Left
		}
		root.Value = temp.Value
		root.Right = DeleteNode(root.Right, temp.Value)
	}
	updateHeight(root)
	return root
}

func PrintInOrder(root *Node) {
	if root != nil {
		PrintInOrder(root.Left)
		fmt.Printf("%d ", root.Value)
		PrintInOrder(root.Right)
	}
}

func PrintPreOrder(root *Node) {
	if root != nil {
		fmt.Printf("%d ", root.Value)
		PrintPreOrder(root.Left)
		PrintPreOrder(root.Right)
	}
}

func DeleteTreePostOrder(root *Node) *Node {
	if root != nil {
		DeleteTreePostOrder(root.Left)
		DeleteTreePostOrder(root.Right)
		fmt.Printf("Usuwam: %d\n", root.Value)
	}
	return nil
}

// --- ALGORYTM DSW ---

func treeToVine(pseudoRoot *Node) int {
	tail := pseudoRoot
	rest := tail.Right
	size := 0
	for rest != nil {
		if rest.Left == nil {
			tail = rest
			rest = rest.Right
			size++
		} else {
			temp := rest.Left
			rest.Left = temp.Right
			temp.Right = rest
			rest = temp
			tail.Right = temp
		}
	}
	return size
}

func compress(scanner *Node, count int) {
	for i := 0; i < count; i++ {
		child := scanner.Right
		scanner.Right = child.Right
		child.Right = scanner.Right.Left
		scanner.Right.Left = child
		scanner = scanner.Right
	}
}

func BalanceDSW(root *Node) *Node {
	pseudoRoot := &Node{Right: root}
	size := treeToVine(pseudoRoot)
	expectedLeaves := size + 1 - int(math.Pow(2, math.Floor(math.Log2(float64(size+1)))))
	compress(pseudoRoot, expectedLeaves)
	size = size - expectedLeaves
	for size > 1 {
		size /= 2
		compress(pseudoRoot, size)
	}
	return pseudoRoot.Right
}

func PrintTreeVisual(n *Node, prefix string, isLeft bool) {
	if n != nil {
		fmt.Printf("%s", prefix)
		if isLeft {
			fmt.Printf("├── ")
			prefix += "│   "
		} else {
			fmt.Printf("└── ")
			prefix += "    "
		}
		fmt.Printf("%d (H:%d)\n", n.Value, height(n))
		PrintTreeVisual(n.Left, prefix, true)
		PrintTreeVisual(n.Right, prefix, false)
	}
}

// Funkcja pomocnicza aby łatwo pobrać wysokość z zewnątrz pakietu
func GetHeight(n *Node) int {
	return height(n)
}