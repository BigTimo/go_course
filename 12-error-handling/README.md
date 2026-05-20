# 第十课：错误处理

## 前置知识
- 第11章：包和模块

## 学习目标
- 掌握error接口的使用
- 学会创建自定义错误
- 理解panic和recover机制
- 掌握错误包装和解包

## 1. error接口

### 1.1 error接口定义
```go
type error interface {
    Error() string
}
```

### 1.2 基本错误处理
```go
import (
    "errors"
    "fmt"
)

func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("除数不能为0")
    }
    return a / b, nil
}

func main() {
    result, err := divide(10, 0)
    if err != nil {
        fmt.Println("错误:", err)
        return
    }
    fmt.Println("结果:", result)
}
```

### 1.3 fmt.Errorf
```go
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("不能将 %.2f 除以 0", a)
    }
    return a / b, nil
}
```

### 1.4 错误比较
```go
var ErrNotFound = errors.New("未找到")

func findUser(id int) (string, error) {
    if id != 1 {
        return "", ErrNotFound
    }
    return "张三", nil
}

func main() {
    _, err := findUser(2)
    if errors.Is(err, ErrNotFound) {
        fmt.Println("用户不存在")
    }
}
```

## 2. 自定义错误

### 2.1 自定义错误类型
```go
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("验证错误 [%s]: %s", e.Field, e.Message)
}

func validateAge(age int) error {
    if age < 0 || age > 150 {
        return &ValidationError{
            Field:   "age",
            Message: "年龄必须在0-150之间",
        }
    }
    return nil
}
```

### 2.2 多错误字段
```go
type AppError struct {
    Code    int
    Message string
    Err     error
}

func (e *AppError) Error() string {
    if e.Err != nil {
        return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Err)
    }
    return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
    return e.Err
}
```

### 2.3 errors.As
```go
func main() {
    _, err := validateAge(200)
    var ve *ValidationError
    if errors.As(err, &ve) {
        fmt.Printf("字段: %s\n", ve.Field)
        fmt.Printf("消息: %s\n", ve.Message)
    }
}
```

## 3. panic和recover

### 3.1 panic
```go
func divide(a, b int) int {
    if b == 0 {
        panic("除数不能为0")
    }
    return a / b
}

func main() {
    result := divide(10, 0) // 会触发panic
    fmt.Println(result)
}
```

### 3.2 recover
```go
func safeDivide(a, b int) (result int, err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("捕获到panic: %v", r)
        }
    }()

    if b == 0 {
        panic("除数不能为0")
    }
    return a / b, nil
}

func main() {
    result, err := safeDivide(10, 0)
    if err != nil {
        fmt.Println("错误:", err)
    } else {
        fmt.Println("结果:", result)
    }
}
```

### 3.3 recover最佳实践
```go
func serverError(w http.ResponseWriter, r *http.Request) {
    defer func() {
        if err := recover(); err != nil {
            log.Printf("panic recovered: %v", err)
            http.Error(w, "Internal Server Error", 500)
        }
    }()

    // 处理请求
    // ...
}
```

## 4. 错误包装

### 4.1 fmt.Errorf与%w
```go
func readFile(filename string) ([]byte, error) {
    data, err := os.ReadFile(filename)
    if err != nil {
        return nil, fmt.Errorf("读取文件 %s 失败: %w", filename, err)
    }
    return data, nil
}

func processFile(filename string) error {
    _, err := readFile(filename)
    if err != nil {
        return fmt.Errorf("处理文件失败: %w", err)
    }
    return nil
}

func main() {
    err := processFile("test.txt")
    if err != nil {
        fmt.Println(err)
        // "处理文件失败: 读取文件 test.txt 失败: open test.txt: no such file or directory"

        // 检查原始错误
        if errors.Is(err, os.ErrNotExist) {
            fmt.Println("文件不存在")
        }
    }
}
```

### 4.2 错误链
```go
var ErrDatabase = errors.New("数据库错误")
var ErrTimeout = errors.New("超时")

func query(sql string) error {
    return fmt.Errorf("执行查询失败: %w: %w", ErrDatabase, ErrTimeout)
}

func main() {
    err := query("SELECT * FROM users")
    fmt.Println(err)

    // 检查错误链中是否包含特定错误
    if errors.Is(err, ErrDatabase) {
        fmt.Println("包含数据库错误")
    }
    if errors.Is(err, ErrTimeout) {
        fmt.Println("包含超时错误")
    }
}
```

## 5. 错误处理最佳实践

### 5.1 及时处理错误
```go
// 好的做法
result, err := doSomething()
if err != nil {
    return err
}

// 不好的做法
result, _ := doSomething() // 忽略错误
```

### 5.2 错误上下文
```go
func processUser(id int) error {
    user, err := findUser(id)
    if err != nil {
        return fmt.Errorf("处理用户 %d 失败: %w", id, err)
    }

    if err := validateUser(user); err != nil {
        return fmt.Errorf("验证用户 %s 失败: %w", user.Name, err)
    }

    return nil
}
```

### 5.3 哨兵错误
```go
var (
    ErrNotFound     = errors.New("未找到")
    ErrUnauthorized = errors.New("未授权")
    ErrForbidden    = errors.New("禁止访问")
)

func checkPermission(user string) error {
    if user != "admin" {
        return ErrForbidden
    }
    return nil
}
```

## 6. 代码示例

### 6.1 HTTP错误处理
```go
package main

import (
    "encoding/json"
    "fmt"
    "net/http"
)

type APIError struct {
    StatusCode int    `json:"status_code"`
    Message    string `json:"message"`
}

func (e *APIError) Error() string {
    return fmt.Sprintf("[%d] %s", e.StatusCode, e.Message)
}

func NewAPIError(code int, msg string) *APIError {
    return &APIError{StatusCode: code, Message: msg}
}

func handleRequest(w http.ResponseWriter, r *http.Request) {
    err := processRequest(r)
    if err != nil {
        var apiErr *APIError
        if e, ok := err.(*APIError); ok {
            apiErr = e
        } else {
            apiErr = NewAPIError(500, "内部服务器错误")
        }

        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(apiErr.StatusCode)
        json.NewEncoder(w).Encode(apiErr)
        return
    }

    w.WriteHeader(200)
    fmt.Fprintf(w, `{"message": "成功"}`)
}

func processRequest(r *http.Request) error {
    if r.Method != "GET" {
        return NewAPIError(405, "方法不允许")
    }
    return nil
}
```

### 6.2 重试机制
```go
package main

import (
    "errors"
    "fmt"
    "time"
)

var ErrTemporary = errors.New("临时错误")

func doWithRetry(maxRetries int, fn func() error) error {
    var err error
    for i := 0; i < maxRetries; i++ {
        err = fn()
        if err == nil {
            return nil
        }
        if !errors.Is(err, ErrTemporary) {
            return err
        }
        fmt.Printf("重试 %d/%d...\n", i+1, maxRetries)
        time.Sleep(time.Second * time.Duration(i+1))
    }
    return fmt.Errorf("重试 %d 次后仍然失败: %w", maxRetries, err)
}

func main() {
    attempts := 0
    err := doWithRetry(3, func() error {
        attempts++
        if attempts < 3 {
            return ErrTemporary
        }
        return nil
    })

    if err != nil {
        fmt.Println("最终失败:", err)
    } else {
        fmt.Println("成功！")
    }
}
```

## 课后练习

### 练习1：错误链
创建一个多层函数调用，每层都为错误添加上下文信息，最后在顶层检查原始错误类型。

### 练习2：自定义错误体系
设计一个完整的错误体系，包括不同类型的业务错误、验证错误和系统错误。

### 练习3：recover应用
编写一个安全的goroutine启动函数，能够捕获goroutine中的panic并记录日志。

### 练习4：错误日志
实现一个错误处理中间件，能够记录错误详情、堆栈信息和请求上下文。

## 参考资源
- [Go语言错误处理](https://golang.org/doc/effective_go#errors)
- [error包文档](https://pkg.go.dev/errors)
- [Go错误处理最佳实践](https://go.dev/blog/error-handling-and-go)

## 下一课预告
下一课我们将学习并发编程，包括Goroutine、Channel、Select语句和Context。
