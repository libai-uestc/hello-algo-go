package array_and_linkedlist

import (
	"fmt"
	"testing"
)

/* Driver Code */
func TestMyList(t *testing.T) {
	/* 初始化列表 */
	nums := newMyList()
	/* 在尾部添加元素 */
	nums.add(1)
	nums.add(3)
	nums.add(2)
	nums.add(5)
	nums.add(4)
	fmt.Printf("列表 nums = %v ，容量 = %v ，长度 = %v\n", nums.toArray(), nums.capacity(), nums.size())

	/* 在中间插入元素 */
	nums.insert(6, 3)
	fmt.Printf("在索引 3 处插入数字 6 ，得到 nums = %v\n", nums.toArray())

	/* 删除元素 */
	nums.remove(3)
	fmt.Printf("删除索引 3 处的元素，得到 nums = %v\n", nums.toArray())

	/* 访问元素 */
	num := nums.get(1)
	fmt.Printf("访问索引 1 处的元素，得到 num = %v\n", num)

	/* 更新元素 */
	nums.set(0, 1)
	fmt.Printf("将索引 1 处的元素更新为 0 ，得到 nums = %v\n", nums.toArray())

	/* 测试扩容机制 */
	for i := 0; i < 10; i++ {
		// 在 i = 5 时，列表长度将超出列表容量，此时触发扩容机制
		nums.add(i)
	}
	fmt.Printf("扩容后的列表 nums = %v ，容量 = %v ，长度 = %v\n", nums.toArray(), nums.capacity(), nums.size())
}

// PS C:\Users\18101\Desktop\hello-algo> go test -v .\hello-algo-go\array_and_linkedlist\ -run=^TestMyList$ count=1
// === RUN   TestMyList
// 列表 nums = [1 3 2 5 4] ，容量 = 10 ，长度 = 5
// 在索引 3 处插入数字 6 ，得到 nums = [1 3 2 6 5 4]
// 删除索引 3 处的元素，得到 nums = [1 3 2 5 4]
// 访问索引 1 处的元素，得到 num = 3
// 将索引 1 处的元素更新为 0 ，得到 nums = [1 0 2 5 4]
// 扩容后的列表 nums = [1 0 2 5 4 0 1 2 3 4 5 6 7 8 9] ，容量 = 20 ，长度 = 15
// --- PASS: TestMyList (0.00s)
// PASS
// ok      hello-algo-go/hello-algo-go/array_and_linkedlist        5.323s
