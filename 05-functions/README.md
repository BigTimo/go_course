# 第五课：函数

## 前置知识
- 第04章：流程控制

## 学习目标
- 掌握函数的定义和调用
- 理解多返回值的使用
- 学会使用可变参数
- 掌握匿名函数和闭包
- 理解defer语句的用法
- 学会使用log和slog进行日志记录

## 1. 函数定义和调用

### 1.1 基本函数定义
```go
func 函数名(参数列表) 返回值类型 {
    // 函数体
    return 返回值
}
```

### 1.2 无参数无返回值
```go
func sayHello() {
    fmt.Println("Hello, Go!")
}
```

### 1.3 有参数有返回值
```go
func add(a int, b int) int {
    return a + b
}
```

### 1.4 参数简写
```go
func add(a, b int) int {
    return a + b
}
```

### 1.5 命名返回值（错误处理预览，详见第12章）
```go
func divide(a, b float64) (result float64, err error) {
    if b == 0 {
        err = errors.New("除数不能为0")
        return
    }
    result = a / b
    return
}
```

## 2. 多返回值

### 2.1 多返回值函数
```go
func swap(a, b int) (int, int) {
    return b, a
}

x, y := swap(10, 20)
fmt.Println(x, y) // 20 10
```

### 2.2 忽略某个返回值
```go
name, _ := getData()
```

### 2.3 错误处理模式
```go
func readFile(filename string) (string, error) {
    data, err := os.ReadFile(filename)
    if err != nil {
        return "", err
    }
    return string(data), nil
}
```

## 3. 可变参数

### 3.1 可变参数函数
```go
func sum(numbers ...int) int {
    total := 0
    for _, num := range numbers {
        total += num
    }
    return total
}

fmt.Println(sum(1, 2, 3))       // 6
fmt.Println(sum(1, 2, 3, 4, 5)) // 15
```

### 3.2 可变参数与其他参数
```go
func greet(greeting string, names ...string) {
    for _, name := range names {
        fmt.Printf("%s, %s!\n", greeting, name)
    }
}
```

### 3.3 展开切片
```go
numbers := []int{1, 2, 3, 4, 5}
total := sum(numbers...)
```

## 4. 匿名函数和闭包

### 4.1 匿名函数
```go
// 定义并立即调用
func() {
    fmt.Println("匿名函数")
}()

// 赋值给变量
add := func(a, b int) int {
    return a + b
}
fmt.Println(add(10, 20)) // 30
```

### 4.2 闭包
```go
func counter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}

c := counter()
fmt.Println(c()) // 1
fmt.Println(c()) // 2
fmt.Println(c()) // 3
```

### 4.3 闭包的应用
```go
func adder(base int) func(int) int {
    return func(x int) int {
        return base + x
    }
}

add10 := adder(10)
add20 := adder(20)

fmt.Println(add10(5)) // 15
fmt.Println(add20(5)) // 25
```

## 5. defer语句

### 5.1 基本用法
```go
func main() {
    defer fmt.Println("最后执行")
    fmt.Println("先执行")
}
// 输出:
// 先执行
// 最后执行
```

### 5.2 多个defer
```go
func main() {
    defer fmt.Println("第一个defer")
    defer fmt.Println("第二个defer")
    defer fmt.Println("第三个defer")
}
// 输出（LIFO顺序）:
// 第三个defer
// 第二个defer
// 第一个defer
```

### 5.3 defer的常见用途
```go
func readFile(filename string) error {
    file, err := os.Open(filename)
    if err != nil {
        return err
    }
    defer file.Close() // 确保文件关闭

    // 读取文件内容
    return nil
}
```

### 5.4 defer与匿名函数
```go
func main() {
    x := 10
    defer func() {
        fmt.Println("defer中的x:", x) // 100
    }()
    x = 100
}
```

## 6. 函数作为参数

### 6.1 高阶函数
```go
func apply(a, b int, op func(int, int) int) int {
    return op(a, b)
}

add := func(a, b int) int { return a + b }
multiply := func(a, b int) int { return a * b }

fmt.Println(apply(10, 20, add))      // 30
fmt.Println(apply(10, 20, multiply)) // 200
```

### 6.2 回调函数
```go
func process(data []int, callback func(int) int) []int {
    result := make([]int, len(data))
    for i, v := range data {
        result[i] = callback(v)
    }
    return result
}

double := func(x int) int { return x * 2 }
data := []int{1, 2, 3, 4, 5}
fmt.Println(process(data, double)) // [2 4 6 8 10]
```

## 7. init函数

### 7.1 init函数特点
```go
package main

import "fmt"

func init() {
    fmt.Println("init函数执行")
}

func main() {
    fmt.Println("main函数执行")
}
// 输出:
// init函数执行
// main函数执行
```

### 7.2 多个init函数
Go允许在一个包中定义多个init函数，它们按定义顺序执行。

## 8. 日志基础

### 8.1 标准log包
Go标准库提供了基本的日志功能。

```go
package main

import (
    "log"
    "os"
)

func main() {
    // 基本日志
    log.Println("这是一条日志")

    // 带时间戳的日志
    log.SetFlags(log.LstdFlags | log.Lshortfile)
    log.Println("带文件名和行号的日志")

    // 致命日志（会调用os.Exit(1)）
    // log.Fatal("致命错误")

    // 恐慌日志（会调用panic()）
    // log.Panic("恐慌错误")

    // 自定义日志输出
    file, err := os.Create("app.log")
    if err != nil {
        log.Fatal(err)
    }
    defer file.Close()
    log.SetOutput(file)
    log.Println("日志写入文件")
}
```

### 8.2 log/slog结构化日志
Go 1.21引入了结构化日志包slog。

```go
package main

import (
    "log/slog"
    "os"
)

func main() {
    // 创建JSON格式的handler
    handler := slog.NewJSONHandler(os.Stdout, nil)
    logger := slog.New(handler)

    // 基本日志
    logger.Info("用户登录",
        "userID", "12345",
        "ip", "192.168.1.1",
    )

    // 带级别的日志
    logger.Warn("磁盘空间不足",
        "剩余", "10GB",
        "阈值", "5GB",
    )

    // 错误日志
    err := fmt.Errorf("数据库连接失败")
    logger.Error("操作失败",
        "error", err,
        "重试次数", 3,
    )

    // 添加上下文
    logger = logger.With("service", "user-service")
    logger.Info("处理请求", "method", "GET", "path", "/api/users")
}
```

### 8.3 日志级别
```go
package main

import (
    "log/slog"
    "os"
)

func main() {
    // 设置日志级别
    handler := slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
        Level: slog.LevelDebug,  // 最低级别，显示所有日志
    })
    logger := slog.New(handler)

    logger.Debug("调试信息")     // 通常在开发环境使用
    logger.Info("一般信息")      // 生产环境默认级别
    logger.Warn("警告信息")      // 需要关注但不影响运行
    logger.Error("错误信息")     // 发生错误，需要处理
}
```

### 8.4 自定义Logger
```go
package main

import (
    "log/slog"
    "os"
)

// 自定义handler，添加额外字段
type CustomHandler struct {
    inner slog.Handler
}

func (h *CustomHandler) Enabled(ctx context.Context, level slog.Level) bool {
    return h.inner.Enabled(ctx, level)
}

func (h *CustomHandler) Handle(ctx context.Context, r slog.Record) error {
    r.AddAttrs(slog.String("app", "my-app"))
    return h.inner.Handle(ctx, r)
}

func (h *CustomHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
    return &CustomHandler{inner: h.inner.WithAttrs(attrs)}
}

func (h *CustomHandler) WithGroup(name string) slog.Handler {
    return &CustomHandler{inner: h.inner.WithGroup(name)}
}

func main() {
    handler := &CustomHandler{
        inner: slog.NewTextHandler(os.Stdout, nil),
    }
    logger := slog.New(handler)

    logger.Info("自定义handler示例", "key", "value")
    // 输出包含 app=my-app 字段
}
```

## 9. 代码示例

### 9.1 计算器函数
```go
package main

import (
    "errors"
    "fmt"
)

func calculate(a, b float64, op string) (float64, error) {
    switch op {
    case "+":
        return a + b, nil
    case "-":
        return a - b, nil
    case "*":
        return a * b, nil
    case "/":
        if b == 0 {
            return 0, errors.New("除数不能为0")
        }
        return a / b, nil
    default:
        return 0, errors.New("不支持的运算符")
    }
}

func main() {
    result, err := calculate(10, 5, "+")
    if err != nil {
        fmt.Println("错误:", err)
        return
    }
    fmt.Println("10 + 5 =", result)
}
```

### 9.2 斐波那契函数
```go
package main

import "fmt"

func fibonacci(n int) []int {
    if n <= 0 {
        return nil
    }
    fib := make([]int, n)
    fib[0] = 0
    if n > 1 {
        fib[1] = 1
    }
    for i := 2; i < n; i++ {
        fib[i] = fib[i-1] + fib[i-2]
    }
    return fib
}

func main() {
    fmt.Println(fibonacci(10))
}
```

## 课后练习

### 练习1：递归函数
编写一个递归函数计算阶乘。

### 练习2：函数组合
编写一个函数，接受两个函数作为参数，返回一个新的函数，新函数是两个参数函数的组合。

### 练习3：缓存函数
编写一个带缓存功能的函数，对于相同的输入直接返回缓存结果。

### 练习4：错误处理
编写一个函数，模拟文件操作，使用多返回值和defer进行错误处理。

## 参考资源
- [Go语言函数](https://golang.org/doc/effective_go#functions)
- [Go语言闭包](https://golang.org/doc/effective_go#closure)
- [Go语言defer](https://golang.org/doc/effective_go#defer)

## 下一课预告
下一课我们将学习测试基础，包括testing包、表驱动测试和基准测试。
