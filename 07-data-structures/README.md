# 第六课：数据结构

## 前置知识
- 第06章：测试基础

## 学习目标
- 掌握数组的定义和使用
- 理解切片（Slice）的概念和操作
- 学会使用映射（Map）
- 掌握字符串处理技巧

## 1. 数组

### 1.1 数组定义
```go
var arr [5]int                    // 声明长度为5的整数数组
arr2 := [3]string{"a", "b", "c"} // 声明并初始化
arr3 := [...]int{1, 2, 3}        // 自动推断长度
```

### 1.2 数组操作
```go
arr := [5]int{1, 2, 3, 4, 5}
arr[0] = 10           // 修改元素
fmt.Println(arr[0])   // 访问元素
fmt.Println(len(arr)) // 数组长度
```

### 1.3 多维数组
```go
matrix := [3][3]int{
    {1, 2, 3},
    {4, 5, 6},
    {7, 8, 9},
}
fmt.Println(matrix[1][2]) // 6
```

### 1.4 数组遍历
```go
arr := [5]int{10, 20, 30, 40, 50}

// for循环
for i := 0; i < len(arr); i++ {
    fmt.Printf("索引: %d, 值: %d\n", i, arr[i])
}

// range遍历
for index, value := range arr {
    fmt.Printf("索引: %d, 值: %d\n", index, value)
}
```

## 2. 切片（Slice）

### 2.1 切片定义
```go
var s []int                        // 声明切片
s2 := []int{1, 2, 3, 4, 5}       // 声明并初始化
s3 := make([]int, 5)              // 使用make创建，长度为5
s4 := make([]int, 5, 10)          // 长度5，容量10
```

### 2.2 切片操作
```go
s := []int{1, 2, 3, 4, 5}

// 追加元素
s = append(s, 6)
s = append(s, 7, 8, 9)

// 追加另一个切片
s2 := []int{10, 11}
s = append(s, s2...)

// 切片截取
sub := s[1:4]    // 索引1到3
sub2 := s[:3]    // 前3个元素
sub3 := s[2:]    // 从索引2开始
```

### 2.3 切片的长度和容量
```go
s := make([]int, 3, 5)
fmt.Println(len(s)) // 3 - 长度
fmt.Println(cap(s)) // 5 - 容量
```

### 2.4 切片复制
```go
src := []int{1, 2, 3, 4, 5}
dst := make([]int, len(src))
copy(dst, src)
fmt.Println(dst) // [1 2 3 4 5]
```

### 2.5 切片与数组的区别

```
// 数组：必须写固定长度
var a [5]int
b := [3]int{1,2,3}
c := [...]int{1,2,3} // 还是数组，编译器帮你算长度

// 切片：不写长度
var s []int
s2 := []int{1,2,3}
```

- 数组是固定长度，切片是动态长度
- 数组是值类型，切片是引用类型
- 切片底层使用数组实现

## 3. 映射（Map）

### 3.1 Map定义
```go
var m map[string]int                  // 声明map
m2 := map[string]int{"a": 1, "b": 2} // 声明并初始化
m3 := make(map[string]int)            // 使用make创建
```

### 3.2 Map操作
```go
m := make(map[string]int)

// 添加/修改元素
m["age"] = 25
m["score"] = 100

// 访问元素
age := m["age"]
fmt.Println(age) // 25

// 检查键是否存在
value, ok := m["name"]
if ok {
    fmt.Println("name:", value)
} else {
    fmt.Println("name不存在")
}

// 删除元素
delete(m, "age")

// 获取长度
fmt.Println(len(m))
```

### 3.3 Map遍历
```go
m := map[string]int{"a": 1, "b": 2, "c": 3}

for key, value := range m {
    fmt.Printf("键: %s, 值: %d\n", key, value)
}
```

### 3.4 嵌套Map
```go
students := map[string]map[string]int{
    "张三": {"语文": 90, "数学": 85},
    "李四": {"语文": 88, "数学": 92},
}

fmt.Println(students["张三"]["数学"]) // 85
```

## 4. 字符串进阶

> **前置知识**：strings包和strconv包的基础用法已在第03章（基础语法）中介绍。本章仅介绍字符串的进阶用法。

### 4.1 字符串与字节
```go
s := "Hello, 世界"

// 字符串转字节切片
b := []byte(s)

// 字节切片转字符串
s2 := string(b)

// 字符串转rune切片
r := []rune(s)
```

## 5. 代码示例

### 5.1 统计字符频率
```go
package main

import "fmt"

func charFrequency(s string) map[rune]int {
    freq := make(map[rune]int)
    for _, ch := range s {
        freq[ch]++
    }
    return freq
}

func main() {
    s := "hello, world"
    freq := charFrequency(s)
    for ch, count := range freq {
        fmt.Printf("'%c': %d\n", ch, count)
    }
}
```

### 5.2 切片去重
```go
package main

import "fmt"

func removeDuplicates(s []int) []int {
    seen := make(map[int]bool)
    result := []int{}
    for _, v := range s {
        if !seen[v] {
            seen[v] = true
            result = append(result, v)
        }
    }
    return result
}

func main() {
    data := []int{1, 2, 3, 2, 4, 3, 5, 1}
    fmt.Println(removeDuplicates(data)) // [1 2 3 4 5]
}
```

## 课后练习

### 练习1：切片操作
编写一个函数，将两个已排序的切片合并为一个有序切片。

### 练习2：Map统计
编写一个程序，统计一段文本中每个单词出现的次数。

### 练习3：矩阵转置
编写一个函数，对二维数组进行矩阵转置。

### 练习4：字符串处理
编写一个函数，将驼峰命名转换为下划线命名（如 "helloWorld" -> "hello_world"）。

## 参考资源
- [Go语言数组和切片](https://golang.org/doc/effective_go#slices)
- [Go语言Map](https://golang.org/doc/effective_go#maps)
- [strings包文档](https://pkg.go.dev/strings)
- [strconv包文档](https://pkg.go.dev/strconv)

## 下一课预告
下一课我们将学习结构体，包括结构体定义、方法和嵌入等。
