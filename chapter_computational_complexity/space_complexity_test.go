package chaptercomputationalcomplexity

import (
	"hello-algo-go/hello-algo-go/pkg"
	"testing"
)

func TestSpaceComplexity(t *testing.T) {
	n := 5
	// 常数阶
	spaceConstant(n)
	// 线性阶
	spaceLinear(n)
	spaceLinearRecur(n)
	// 平方阶
	spaceQuadratic(n)
	spaceQuadraticRecur(n)
	// 指数阶
	root := buildTree(n)
	pkg.PrintTree(root)
}

/*
go test -v .\hello-algo-go\chapter_computational_complexity\ -run=^TestSpaceComplexity$ -count=1
=== RUN   TestSpaceComplexity
递归 n = 5
递归 n = 4
递归 n = 3
递归 n = 2
递归 n = 1
递归 n = 5 中的 nums 长度 = 5
递归 n = 4 中的 nums 长度 = 4
递归 n = 3 中的 nums 长度 = 3
递归 n = 2 中的 nums 长度 = 2
递归 n = 1 中的 nums 长度 = 1
                /———0
            /———0
           |    \———0
        /———0
       |   |    /———0
       |    \———0
       |        \———0
    /———0
   |   |        /———0
   |   |    /———0
   |   |   |    \———0
   |    \———0
   |       |    /———0
   |        \———0
   |            \———0
———0
   |            /———0
   |        /———0
   |       |    \———0
   |    /———0
   |   |   |    /———0
   |   |    \———0
   |   |        \———0
    \———0
       |        /———0
       |    /———0
       |   |    \———0
        \———0
           |    /———0
            \———0
                \———0
--- PASS: TestSpaceComplexity (0.00s)
PASS
ok      hello-algo-go/hello-algo-go/chapter_computational_complexity    1.405s
PS C:\Users\18101\Desktop\hello-algo>
*/
