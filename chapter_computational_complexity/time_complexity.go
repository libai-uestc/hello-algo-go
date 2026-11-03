package chaptercomputationalcomplexity

func constant(n int) int {
	count := 0
	size := n
	for i := 0; i < size; i++ {
		count++
	}
	return count
}

func linear(n int) int {
	count := 0
	for i := 0; i < n; i++ {
		count++
	}
	return count
}

func arrayTraversal(nums []int) int {
	count := 0
	for range nums {
		count++
	}
	return count
}

func quadratic(n int) int {
	count := 0
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			count++
		}
	}
	return count
}

func bubbleSort(nums []int) int {
	count := 0
	for i := len(nums) - 1; i > 0; i-- {
		for j := 0; j < i; j++ {
			tmp := nums[j]
			nums[j] = nums[j+1]
			nums[j+1] = tmp
			count += 3
		}
	}
	return count
}

/* 指数阶（循环实现）*/
func exponential(n int) int {
	count, base := 0, 1
	for i := 0; i < n; i++ {
		for j := 0; j < base; j++ {
			count++
		}
		base *= 2
	}
	return count
}

// 2^n - 1

/* 指数阶（递归实现）*/
func expRecur(n int) int {
	if n == 1 {
		return 1
	}
	return expRecur(n-1) + expRecur(n-1) + 1
}

func logarithmic(n int) int {
	count := 0
	for n > 1 {
		n = n / 2
		count++
	}
	return count
}

func logRecur(n int) int {
	if n <= 1 {
		return 0
	}
	return logRecur(n/2) + 1
}

func linearLogRecur(n int) int {
	if n <= 1 {
		return 1
	}
	count := linearLogRecur(n/2) + linearLogRecur(n/2)
	for i := 0; i < n; i++ {
		count++
	}
	return count
}

func factorialRecur(n int) int {
	if n == 0 {
		return 1
	}
	count := 0
	for i := 0; i < n; i++ {
		count += factorialRecur(n - 1)
	}
	return count
}
