# 第四课：流程控制

## 前置知识
- 第03章：基础语法

## 学习目标
- 掌握if条件语句的使用
- 学会使用for循环
- 理解switch语句的用法
- 掌握break、continue和goto的使用

## 1. if条件语句

### 1.1 基本if语句
```go
if condition {
    // 条件为真时执行
}
```

### 1.2 if-else语句
```go
if condition {
    // 条件为真时执行
} else {
    // 条件为假时执行
}
```

### 1.3 if-else if-else语句
```go
if condition1 {
    // 条件1为真时执行
} else if condition2 {
    // 条件2为真时执行
} else {
    // 所有条件都为假时执行
}
```

### 1.4 if语句的初始化语句
```go
if err := doSomething(); err != nil {
    // 处理错误
}
```

### 1.5 代码示例
```go
package main

import "fmt"

func main() {
    age := 18
    
    if age >= 18 {
        fmt.Println("已成年")
    } else {
        fmt.Println("未成年")
    }
    
    score := 85
    if score >= 90 {
        fmt.Println("优秀")
    } else if score >= 80 {
        fmt.Println("良好")
    } else if score >= 70 {
        fmt.Println("中等")
    } else if score >= 60 {
        fmt.Println("及格")
    } else {
        fmt.Println("不及格")
    }
}
```

## 2. for循环

### 2.1 基本for循环
```go
for i := 0; i < 10; i++ {
    fmt.Println(i)
}
```

### 2.2 while风格的for循环
```go
i := 0
for i < 10 {
    fmt.Println(i)
    i++
}
```

### 2.3 无限循环
```go
for {
    // 无限循环
    // 使用break跳出循环
}
```

### 2.4 for-range循环
```go
// 遍历数组或切片
nums := []int{1, 2, 3, 4, 5}
for index, value := range nums {
    fmt.Printf("索引: %d, 值: %d\n", index, value)
}

// 遍历字符串
for index, char := range "Hello, 世界" {
    fmt.Printf("索引: %d, 字符: %c\n", index, char)
}

// 遍历map
m := map[string]int{"a": 1, "b": 2}
for key, value := range m {
    fmt.Printf("键: %s, 值: %d\n", key, value)
}
```

### 2.5 代码示例
```go
package main

import "fmt"

func main() {
    // 基本for循环
    fmt.Println("基本for循环:")
    for i := 0; i < 5; i++ {
        fmt.Printf("%d ", i)
    }
    fmt.Println()
    
    // while风格
    fmt.Println("while风格:")
    count := 0
    for count < 5 {
        fmt.Printf("%d ", count)
        count++
    }
    fmt.Println()
    
    // 遍历切片
    fmt.Println("遍历切片:")
    fruits := []string{"苹果", "香蕉", "橙子"}
    for index, fruit := range fruits {
        fmt.Printf("%d: %s\n", index, fruit)
    }
}
```

## 3. switch语句

### 3.1 基本switch语句
```go
switch day {
case "Monday":
    fmt.Println("星期一")
case "Tuesday":
    fmt.Println("星期二")
case "Wednesday":
    fmt.Println("星期三")
default:
    fmt.Println("其他")
}
```

### 3.2 多条件匹配
```go
switch day {
case "Saturday", "Sunday":
    fmt.Println("周末")
default:
    fmt.Println("工作日")
}
```

### 3.3 无条件switch
```go
score := 85
switch {
case score >= 90:
    fmt.Println("优秀")
case score >= 80:
    fmt.Println("良好")
case score >= 70:
    fmt.Println("中等")
default:
    fmt.Println("其他")
}
```

### 3.4 switch的fallthrough
```go
switch num {
case 1:
    fmt.Println("一")
    fallthrough
case 2:
    fmt.Println("二")
    fallthrough
case 3:
    fmt.Println("三")
}
```

### 3.5 类型switch（interface{}将在第09章详解）
```go
func checkType(x interface{}) {
    switch x.(type) {
    case int:
        fmt.Println("int")
    case string:
        fmt.Println("string")
    case bool:
        fmt.Println("bool")
    default:
        fmt.Println("unknown")
    }
}
```

### 3.6 代码示例
```go
package main

import "fmt"

func main() {
    // 基本switch
    day := "Monday"
    switch day {
    case "Monday":
        fmt.Println("星期一")
    case "Tuesday":
        fmt.Println("星期二")
    case "Wednesday":
        fmt.Println("星期三")
    default:
        fmt.Println("其他")
    }
    
    // 无条件switch
    score := 85
    switch {
    case score >= 90:
        fmt.Println("优秀")
    case score >= 80:
        fmt.Println("良好")
    case score >= 70:
        fmt.Println("中等")
    default:
        fmt.Println("其他")
    }
}
```

## 4. break和continue

### 4.1 break
```go
for i := 0; i < 10; i++ {
    if i == 5 {
        break  // 跳出循环
    }
    fmt.Println(i)
}
```

### 4.2 continue
```go
for i := 0; i < 10; i++ {
    if i%2 == 0 {
        continue  // 跳过本次循环
    }
    fmt.Println(i)
}
```

### 4.3 带标签的break和continue
```go
outer:
for i := 0; i < 3; i++ {
    for j := 0; j < 3; j++ {
        if j == 1 {
            break outer  // 跳出外层循环
        }
        fmt.Printf("%d-%d ", i, j)
    }
}
```

## 5. goto语句

### 5.1 基本用法
```go
package main

import "fmt"

func main() {
    i := 0
loop:
    if i < 5 {
        fmt.Println(i)
        i++
        goto loop
    }
}
```

### 5.2 注意事项
- 尽量避免使用goto
- 可能导致代码难以理解和维护
- 在某些特殊场景下可能有用

## 6. 综合示例

### 6.1 九九乘法表
```go
package main

import "fmt"

func main() {
    for i := 1; i <= 9; i++ {
        for j := 1; j <= i; j++ {
            fmt.Printf("%d*%d=%d\t", j, i, i*j)
        }
        fmt.Println()
    }
}
```

### 6.2 猜数字游戏
```go
package main

import (
    "fmt"
    "math/rand"
    "time"
)

func main() {
    rand.Seed(time.Now().UnixNano())
    target := rand.Intn(100) + 1
    
    fmt.Println("猜数字游戏 (1-100)")
    
    for {
        var guess int
        fmt.Print("请输入你的猜测: ")
        fmt.Scan(&guess)
        
        if guess == target {
            fmt.Println("恭喜你，猜对了！")
            break
        } else if guess < target {
            fmt.Println("太小了！")
        } else {
            fmt.Println("太大了！")
        }
    }
}
```

## 课后练习

### 练习1：FizzBuzz
编写一个程序，输出1到100的数字，但是：
- 如果数字能被3整除，输出"Fizz"
- 如果数字能被5整除，输出"Buzz"
- 如果数字能同时被3和5整除，输出"FizzBuzz"
- 否则输出数字本身

### 练习2：打印菱形
编写一个程序，打印一个指定大小的菱形。

### 练习3：素数判断
编写一个函数，判断一个数是否为素数，并输出100以内的所有素数。

### 练习4：冒泡排序
实现冒泡排序算法，对一个整数数组进行排序。

## 参考资源
- [Go语言流程控制](https://golang.org/doc/effective_go#if)
- [Go语言for循环](https://golang.org/doc/effective_go#for)
- [Go语言switch](https://golang.org/doc/effective_go#switch)

## 下一课预告
下一课我们将学习函数，包括函数定义、多返回值、匿名函数和闭包等。