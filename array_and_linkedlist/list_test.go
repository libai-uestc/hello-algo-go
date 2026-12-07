package array_and_linkedlist

import (
	"fmt"
	// . "hello-algo-go/hello-algo-go/pkg"
	"sort"
	"testing"
)

func TestList(t *testing.T) {
	nums := []int{1, 3, 2, 5, 4}
	fmt.Println("列表 nums =", nums)

	num := nums[1]
	fmt.Println("访问索引 1 处的元素，得到 num =", num)

	nums[1] = 0
	fmt.Println("将索引 1 处的元素更新为 0 ，得到 nums =", nums)

	nums = nil
	fmt.Println("清空列表后 nums =", nums)

	nums = append(nums, 1)
	nums = append(nums, 3)
	nums = append(nums, 2)
	nums = append(nums, 5)
	nums = append(nums, 4)
	fmt.Println("添加元素后 nums =", nums)

	nums = append(nums[:3], append([]int{6}, nums[3:]...)...)
	fmt.Println("在索引 3 处插入数字 6 ，得到 nums =", nums)

	nums = append(nums[:3], nums[4:]...) // 删除索引3处的元素
	fmt.Println("删除索引 3 处的元素，得到 nums =", nums)

	count := 0
	for i := 0; i < len(nums); i++ {
		count += nums[i]
	}
	count = 0
	for _, x := range nums {
		count += x
	}

	nums1 := []int{6, 8, 7, 10, 9}
	nums = append(nums, nums1...)
	fmt.Println("将列表 nums1 拼接到 nums 之后，得到 nums =", nums)

	/* 排序列表 */
	sort.Ints(nums) // 排序后，列表元素从小到大排列
	fmt.Println("排序列表后 nums =", nums)
}

// PS C:\Users\18101\Desktop\hello-algo> go test -v .\hello-algo-go\array_and_linkedlist\ -run=^TestList$ count=1
// === RUN   TestList
// 列表 nums = [1 3 2 5 4]
// 访问索引 1 处的元素，得到 num = 3
// 将索引 1 处的元素更新为 0 ，得到 nums = [1 0 2 5 4]
// 清空列表后 nums = []
// 添加元素后 nums = [1 3 2 5 4]
// 在索引 3 处插入数字 6 ，得到 nums = [1 3 2 6 5 4]
// 删除索引 3 处的元素，得到 nums = [1 3 2 5 4]
// 将列表 nums1 拼接到 nums 之后，得到 nums = [1 3 2 5 4 6 8 7 10 9]
// 排序列表后 nums = [1 2 3 4 5 6 7 8 9 10]
// --- PASS: TestList (0.00s)
// PASS
// ok      hello-algo-go/hello-algo-go/array_and_linkedlist        1.072s
