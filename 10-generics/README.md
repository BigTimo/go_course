# 第十课：泛型

## 前置知识
- 第09章：接口（需要理解接口和类型系统）

## 学习目标
- 理解泛型的概念和作用
- 掌握类型参数的定义和使用
- 学会使用类型约束
- 掌握泛型函数和泛型类型

## 1. 泛型简介

### 1.1 什么是泛型
泛型（Generics）是Go 1.18引入的新特性，允许在编写代码时使用类型参数，而不是具体的类型。

**没有泛型时的问题**：
```go
// 需要为每种类型写一个函数
func SumInts(nums []int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}

func SumFloats(nums []float64) float64 {
    total := 0.0
    for _, n := range nums {
        total += n
    }
    return total
}
```

**使用泛型**：
```go
// 一个函数处理多种类型
func Sum[T int | float64](nums []T) T {
    var total T
    for _, n := range nums {
        total += n
    }
    return total
}
```

### 1.2 泛型的优势
- **代码复用**：一个函数处理多种类型
- **类型安全**：编译时检查类型
- **性能**：没有运行时开销

## 2. 类型参数

### 2.1 类型参数语法
```go
// 函数泛型
func FunctionName[T Type](params) ReturnType {
    // 函数体
}

// 类型泛型
type TypeName[T Type] struct {
    // 结构体字段
}
```

### 2.2 类型参数示例
```go
package main

import "fmt"

// 泛型函数
func Print[T any](value T) {
    fmt.Println(value)
}

// 多个类型参数
func Pair[K any, V any](key K, value V) {
    fmt.Printf("Key: %v, Value: %v\n", key, value)
}

func main() {
    Print(42)          // T = int
    Print("hello")     // T = string
    Print(3.14)        // T = float64

    Pair("name", "Alice")  // K = string, V = string
    Pair(1, "one")         // K = int, V = string
}
```

## 3. 类型约束

### 3.1 什么是类型约束
类型约束（Type Constraint）指定了类型参数必须满足的条件。

```go
// 定义类型约束
type Number interface {
    int | int8 | int16 | int32 | int64 | float32 | float64
}

// 使用类型约束
func Sum[T Number](nums []T) T {
    var total T
    for _, n := range nums {
        total += n
    }
    return total
}
```

### 3.2 内置类型约束
Go标准库提供了一些常用的类型约束：

```go
// any - 任意类型
func Print[T any](value T) { ... }

// comparable - 可比较类型
func Contains[T comparable](slice []T, target T) bool {
    for _, v := range slice {
        if v == target {
            return true
        }
    }
    return false
}
```

### 3.3 自定义类型约束
```go
// 定义有序类型约束
type Ordered interface {
    ~int | ~int8 | ~int16 | ~int32 | ~int64 |
    ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
    ~float32 | ~float64 | ~string
}

// 使用~表示底层类型
type MyInt int

func Max[T Ordered](a, b T) T {
    if a > b {
        return a
    }
    return b
}
```

### 3.4 类型集合
```go
// 联合类型
type Signed interface {
    ~int | ~int8 | ~int16 | ~int32 | ~int64
}

type Unsigned interface {
    ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64
}

type Integer interface {
    Signed | Unsigned
}

type Float interface {
    ~float32 | ~float64
}

type Number interface {
    Integer | Float
}
```

## 4. 泛型函数

### 4.1 基本泛型函数
```go
package main

import "fmt"

// 查找切片中的最大值
func Max[T Ordered](slice []T) (T, error) {
    if len(slice) == 0 {
        var zero T
        return zero, fmt.Errorf("空切片")
    }

    max := slice[0]
    for _, v := range slice[1:] {
        if v > max {
            max = v
        }
    }
    return max, nil
}

func main() {
    ints := []int{1, 5, 3, 9, 2}
    max, _ := Max(ints)
    fmt.Println("最大值:", max)  // 输出: 最大值: 9

    strs := []string{"apple", "banana", "cherry"}
    maxStr, _ := Max(strs)
    fmt.Println("最大值:", maxStr)  // 输出: 最大值: cherry
}
```

### 4.2 泛型函数与接口
```go
// 定义约束接口
type Stringer interface {
    String() string
}

// 泛型函数接受满足约束的类型
func ToString[T Stringer](value T) string {
    return value.String()
}

// 或者使用any，但在函数体内使用类型断言
func ToAny[T any](value T) any {
    return value
}
```

### 4.3 泛型函数的实际应用
```go
// 过滤切片
func Filter[T any](slice []T, predicate func(T) bool) []T {
    var result []T
    for _, v := range slice {
        if predicate(v) {
            result = append(result, v)
        }
    }
    return result
}

// 映射切片
func Map[T any, R any](slice []T, transform func(T) R) []R {
    result := make([]R, len(slice))
    for i, v := range slice {
        result[i] = transform(v)
    }
    return result
}

// 使用示例
func main() {
    nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

    // 过滤偶数
    evens := Filter(nums, func(n int) bool {
        return n%2 == 0
    })
    fmt.Println("偶数:", evens)  // [2 4 6 8 10]

    // 转换为字符串
    strs := Map(nums, func(n int) string {
        return fmt.Sprintf("#%d", n)
    })
    fmt.Println("字符串:", strs)  // [#1 #2 #3 #4 #5 #6 #7 #8 #9 #10]
}
```

## 5. 泛型类型

### 5.1 泛型结构体
```go
package main

import "fmt"

// 泛型栈
type Stack[T any] struct {
    items []T
}

func (s *Stack[T]) Push(item T) {
    s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, bool) {
    if len(s.items) == 0 {
        var zero T
        return zero, false
    }
    item := s.items[len(s.items)-1]
    s.items = s.items[:len(s.items)-1]
    return item, true
}

func (s *Stack[T]) Size() int {
    return len(s.items)
}

func main() {
    // 整数栈
    intStack := &Stack[int]{}
    intStack.Push(1)
    intStack.Push(2)
    intStack.Push(3)

    if val, ok := intStack.Pop(); ok {
        fmt.Println("弹出:", val)  // 输出: 弹出: 3
    }

    // 字符串栈
    strStack := &Stack[string]{}
    strStack.Push("hello")
    strStack.Push("world")

    if val, ok := strStack.Pop(); ok {
        fmt.Println("弹出:", val)  // 输出: 弹出: world
    }
}
```

### 5.2 泛型队列
```go
// 泛型队列
type Queue[T any] struct {
    items []T
}

func (q *Queue[T]) Enqueue(item T) {
    q.items = append(q.items, item)
}

func (q *Queue[T]) Dequeue() (T, bool) {
    if len(q.items) == 0 {
        var zero T
        return zero, false
    }
    item := q.items[0]
    q.items = q.items[1:]
    return item, true
}

func (q *Queue[T]) Front() (T, bool) {
    if len(q.items) == 0 {
        var zero T
        return zero, false
    }
    return q.items[0], true
}
```

### 5.3 泛型链表
```go
// 泛型链表节点
type Node[T any] struct {
    Value T
    Next  *Node[T]
}

// 泛型链表
type LinkedList[T any] struct {
    Head *Node[T]
    Size int
}

func (l *LinkedList[T]) Append(value T) {
    newNode := &Node[T]{Value: value}
    if l.Head == nil {
        l.Head = newNode
    } else {
        current := l.Head
        for current.Next != nil {
            current = current.Next
        }
        current.Next = newNode
    }
    l.Size++
}

func (l *LinkedList[T]) ToSlice() []T {
    result := make([]T, 0, l.Size)
    current := l.Head
    for current != nil {
        result = append(result, current.Value)
        current = current.Next
    }
    return result
}
```

### 5.4 泛型Map
```go
// 泛型Map（简化版）
type Map[K comparable, V any] struct {
    data map[K]V
}

func NewMap[K comparable, V any]() *Map[K, V] {
    return &Map[K, V]{
        data: make(map[K]V),
    }
}

func (m *Map[K, V]) Set(key K, value V) {
    m.data[key] = value
}

func (m *Map[K, V]) Get(key K) (V, bool) {
    val, ok := m.data[key]
    return val, ok
}

func (m *Map[K, V]) Delete(key K) {
    delete(m.data, key)
}

func (m *Map[K, V]) Keys() []K {
    keys := make([]K, 0, len(m.data))
    for k := range m.data {
        keys = append(keys, k)
    }
    return keys
}
```

## 6. 泛型的限制

### 6.1 不支持的操作
```go
// ❌ 不能在泛型函数中使用 == 比较（除非约束包含comparable）
func Equal[T any](a, b T) bool {
    return a == b  // 编译错误
}

// ✅ 使用comparable约束
func Equal[T comparable](a, b T) bool {
    return a == b
}

// ❌ 不能在泛型函数中使用 + 运算符（除非约束允许）
func Add[T any](a, b T) T {
    return a + b  // 编译错误
}

// ✅ 定义允许 + 的约束
type Addable interface {
    int | float64 | string
}

func Add[T Addable](a, b T) T {
    return a + b
}
```

### 6.2 类型推断
```go
// Go可以自动推断类型参数
func Print[T any](value T) {
    fmt.Println(value)
}

func main() {
    Print(42)      // 自动推断 T = int
    Print("hello") // 自动推断 T = string

    // 有时需要显式指定
    Print[int](42)
}
```

## 7. 代码示例

### 示例1：泛型数据结构
```go
package main

import "fmt"

// 泛型二叉树
type TreeNode[T any] struct {
    Value T
    Left  *TreeNode[T]
    Right *TreeNode[T]
}

func NewTreeNode[T any](value T) *TreeNode[T] {
    return &TreeNode[T]{Value: value}
}

func (n *TreeNode[T]) Insert(value T, compare func(T, T) int) {
    if compare(value, n.Value) < 0 {
        if n.Left == nil {
            n.Left = NewTreeNode(value)
        } else {
            n.Left.Insert(value, compare)
        }
    } else {
        if n.Right == nil {
            n.Right = NewTreeNode(value)
        } else {
            n.Right.Insert(value, compare)
        }
    }
}

func (n *TreeNode[T]) InOrder() []T {
    var result []T
    if n.Left != nil {
        result = append(result, n.Left.InOrder()...)
    }
    result = append(result, n.Value)
    if n.Right != nil {
        result = append(result, n.Right.InOrder()...)
    }
    return result
}

func main() {
    compare := func(a, b int) int {
        if a < b {
            return -1
        } else if a > b {
            return 1
        }
        return 0
    }

    root := NewTreeNode(5)
    root.Insert(3, compare)
    root.Insert(7, compare)
    root.Insert(1, compare)
    root.Insert(9, compare)

    fmt.Println("中序遍历:", root.InOrder())  // [1 3 5 7 9]
}
```

### 示例2：泛型工具函数
```go
package main

import "fmt"

// 去重
func Unique[T comparable](slice []T) []T {
    seen := make(map[T]bool)
    result := []T{}
    for _, v := range slice {
        if !seen[v] {
            seen[v] = true
            result = append(result, v)
        }
    }
    return result
}

// 分组
func GroupBy[T any, K comparable](slice []T, keyFunc func(T) K) map[K][]T {
    result := make(map[K][]T)
    for _, v := range slice {
        key := keyFunc(v)
        result[key] = append(result[key], v)
    }
    return result
}

// 扁平化
func Flatten[T any](slices [][]T) []T {
    var result []T
    for _, slice := range slices {
        result = append(result, slice...)
    }
    return result
}

func main() {
    nums := []int{1, 2, 2, 3, 3, 3, 4, 4, 4, 4}
    fmt.Println("去重:", Unique(nums))  // [1 2 3 4]

    words := []string{"apple", "banana", "avocado", "blueberry", "cherry"}
    grouped := GroupBy(words, func(s string) byte {
        return s[0]
    })
    fmt.Println("分组:", grouped)  // map[a:[apple avocado] b:[banana blueberry] c:[cherry]]

    nested := [][]int{{1, 2}, {3, 4}, {5, 6}}
    fmt.Println("扁平化:", Flatten(nested))  // [1 2 3 4 5 6]
}
```

## 练习题

### 练习1：泛型Min函数
编写泛型函数`Min[T Ordered](a, b T) T`，返回两个值中的较小值。

### 练习2：泛型Contains函数
编写泛型函数`Contains[T comparable](slice []T, target T) bool`，判断切片是否包含指定元素。

### 练习3：泛型Set数据结构
实现一个泛型Set数据结构，支持以下操作：
- `Add(item T)`：添加元素
- `Remove(item T)`：删除元素
- `Contains(item T) bool`：判断是否包含
- `Size() int`：返回大小
- `ToSlice() []T`：转换为切片

### 练习4：泛型缓存
实现一个泛型缓存数据结构，支持：
- `Set(key string, value T)`：设置缓存
- `Get(key string) (T, bool)`：获取缓存
- `Delete(key string)`：删除缓存
- `Keys() []string`：获取所有键

## 参考资源
- [Go泛型官方文档](https://go.dev/doc/tutorial/generics)
- [Go泛型提案](https://go.dev/blog/generics-proposal)
- [Go泛型设计](https://go.dev/design/43651-type-parameters)
- [Go泛型最佳实践](https://go.dev/blog/when-generics)

## 下一课预告
下一课我们将学习包和模块，包括包的创建、Go Modules和包的可见性。
