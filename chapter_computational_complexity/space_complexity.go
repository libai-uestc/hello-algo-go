package chaptercomputationalcomplexity

import (
	"fmt"
	"hello-algo-go/hello-algo-go/pkg"
	"strconv"
)

type node struct {
	val  int
	next *node
}

func newNode(val int) *node {
	return &node{val: val}
}

func function() int {
	return 0
}

func spaceConstant(n int) {
	const a = 0
	b := 0
	nums := make([]int, 10000)
	node := newNode(0)
	var c int
	for i := 0; i < n; i++ {
		c = 0
	}
	for i := 0; i < n; i++ {
		function()
	}
	b += 0
	c += 0
	nums[0] = 0
	node.val = 0
}

// 线性阶，迭代实现
func spaceLinear(n int) {
	_ = make([]int, n)
	var nodes []*node
	for i := 0; i < n; i++ {
		nodes = append(nodes, newNode(i))
	}
	m := make(map[int]string, n)
	for i := 0; i < n; i++ {
		m[i] = strconv.Itoa(i)
	}
}

// 线性，递归实现
func spaceLinearRecur(n int) {
	fmt.Println("递归 n =", n)
	if n == 1 {
		return
	}
	spaceLinearRecur(n - 1)
}

// 平方阶,迭代实现
func spaceQuadratic(n int) {
	numMatrix := make([][]int, n)
	for i := 0; i < n; i++ {
		numMatrix[i] = make([]int, n)
	}
}

// 平方阶，递归实现
func spaceQuadraticRecur(n int) int {
	if n <= 0 {
		return 0
	}
	nums := make([]int, n)
	fmt.Printf("递归 n = %d 中的 nums 长度 = %d \n", n, len(nums))
	return spaceQuadraticRecur(n - 1)
}

// 指数阶，建立满二叉树
func buildTree(n int) *pkg.TreeNode {
	if n == 0 {
		return nil
	}
	root := pkg.NewTreeNode(0)
	root.Left = buildTree(n - 1)
	root.Right = buildTree(n - 1)
	return root
}
