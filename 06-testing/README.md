# 第六课：测试基础

## 前置知识
- 第05章：函数（需要理解函数定义和调用）

## 学习目标
- 掌握Go语言testing包的使用
- 学会编写表驱动测试
- 了解基准测试的编写方法
- 掌握测试覆盖率的查看和提升

## 1. testing包基础

### 1.1 测试文件命名
Go语言的测试文件必须以`_test.go`结尾，测试函数必须以`Test`开头。

```
myproject/
├── main.go
└── main_test.go
```

### 1.2 第一个测试
```go
package main

import "testing"

func Add(a, b int) int {
    return a + b
}

func TestAdd(t *testing.T) {
    result := Add(1, 2)
    if result != 3 {
        t.Errorf("Add(1, 2) = %d; want 3", result)
    }
}
```

### 1.3 运行测试
```bash
# 运行当前包的测试
go test

# 运行详细模式
go test -v

# 运行特定测试
go test -run TestAdd

# 运行所有子目录的测试
go test ./...
```

### 1.4 测试辅助方法
```go
func TestAdd(t *testing.T) {
    result := Add(1, 2)
    if result != 3 {
        t.Errorf("Add(1, 2) = %d; want 3", result)
    }
}

func TestAddFailure(t *testing.T) {
    result := Add(1, 2)
    if result != 3 {
        t.Fatalf("Add(1, 2) = %d; want 3", result)  // 立即终止测试
    }
}

func TestAddLog(t *testing.T) {
    t.Log("测试Add函数")  // 仅在-v模式下显示
    result := Add(1, 2)
    if result != 3 {
        t.Errorf("Add(1, 2) = %d; want 3", result)
    }
}
```

**t.Error vs t.Fatal**：
- `t.Error`：记录错误但继续执行
- `t.Fatal`：记录错误并立即终止当前测试

## 2. 表驱动测试

### 2.1 什么是表驱动测试
表驱动测试是Go语言推荐的测试模式，将测试用例组织成表格形式。

```go
func TestAddTableDriven(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"正数相加", 1, 2, 3},
        {"负数相加", -1, -2, -3},
        {"零值", 0, 0, 0},
        {"正负混合", 1, -1, 0},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := Add(tt.a, tt.b)
            if result != tt.expected {
                t.Errorf("Add(%d, %d) = %d; want %d", tt.a, tt.b, result, tt.expected)
            }
        })
    }
}
```

### 2.2 子测试
使用`t.Run`创建子测试，可以单独运行特定的测试用例。

```bash
# 运行所有子测试
go test -run TestAddTableDriven

# 运行特定子测试
go test -run TestAddTableDriven/正数相加
```

### 2.3 表驱动测试的优势
- **易于添加新用例**：只需在表格中添加一行
- **测试用例清晰**：输入和预期输出一目了然
- **便于维护**：修改测试逻辑只需改一处
- **支持子测试**：可以单独运行失败的用例

## 3. 基准测试

### 3.1 编写基准测试
基准测试函数以`Benchmark`开头，接受`*testing.B`参数。

```go
func BenchmarkAdd(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Add(1, 2)
    }
}
```

### 3.2 运行基准测试
```bash
# 运行基准测试
go test -bench=.

# 运行特定基准测试
go test -bench=BenchmarkAdd

# 显示内存分配
go test -bench=. -benchmem

# 设置运行时间
go test -bench=. -benchtime=5s
```

### 3.3 基准测试输出解读
```
BenchmarkAdd-8   	1000000000	         0.25 ns/op	       0 B/op	       0 allocs/op
```

- `BenchmarkAdd-8`：测试名称，8表示GOMAXPROCS
- `1000000000`：运行次数
- `0.25 ns/op`：每次操作耗时
- `0 B/op`：每次操作分配的内存
- `0 allocs/op`：每次操作的内存分配次数

### 3.4 重置计时器
```go
func BenchmarkAddWithSetup(b *testing.B) {
    // 初始化代码
    data := make([]int, 1000)
    for i := range data {
        data[i] = i
    }

    b.ResetTimer()  // 重置计时器，排除初始化时间
    for i := 0; i < b.N; i++ {
        Sum(data)
    }
}
```

## 4. 测试覆盖率

### 4.1 查看测试覆盖率
```bash
# 显示覆盖率百分比
go test -cover

# 生成覆盖率报告
go test -coverprofile=coverage.out

# 在浏览器中查看覆盖率
go tool cover -html=coverage.out
```

### 4.2 覆盖率报告解读
覆盖率报告用颜色标识：
- **绿色**：已覆盖的代码
- **红色**：未覆盖的代码
- **灰色**：不可执行的代码（如声明）

### 4.3 提高覆盖率的技巧
```go
// 被测函数
func Divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("除数不能为零")
    }
    return a / b, nil
}

// 测试函数 - 覆盖正常和错误路径
func TestDivide(t *testing.T) {
    // 测试正常路径
    result, err := Divide(10, 2)
    if err != nil {
        t.Errorf("Divide(10, 2) 返回错误: %v", err)
    }
    if result != 5 {
        t.Errorf("Divide(10, 2) = %f; want 5", result)
    }

    // 测试错误路径
    _, err = Divide(10, 0)
    if err == nil {
        t.Error("Divide(10, 0) 应该返回错误")
    }
}
```

## 5. 测试最佳实践

### 5.1 测试命名规范
```go
// 好的命名
func TestAdd_PositiveNumbers(t *testing.T) { ... }
func TestDivide_ByZero(t *testing.T) { ... }

// 不好的命名
func Test1(t *testing.T) { ... }
func TestFunction(t *testing.T) { ... }
```

### 5.2 测试文件组织
```
mypackage/
├── calculator.go        # 业务代码
├── calculator_test.go   # 测试代码
└── testdata/            # 测试数据
    └── input.txt
```

### 5.3 使用testdata目录
```go
func TestProcessFile(t *testing.T) {
    data, err := os.ReadFile("testdata/input.txt")
    if err != nil {
        t.Fatalf("读取测试数据失败: %v", err)
    }
    // 测试逻辑...
}
```

## 6. 代码示例

### 示例1：完整的测试示例
```go
package calculator

import (
    "errors"
    "testing"
)

func Add(a, b int) int {
    return a + b
}

func Subtract(a, b int) int {
    return a - b
}

func Multiply(a, b int) int {
    return a * b
}

func Divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("除数不能为零")
    }
    return a / b, nil
}

func TestAdd(t *testing.T) {
    tests := []struct {
        name     string
        a, b     int
        expected int
    }{
        {"正数", 1, 2, 3},
        {"负数", -1, -2, -3},
        {"零值", 0, 0, 0},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            if got := Add(tt.a, tt.b); got != tt.expected {
                t.Errorf("Add(%d, %d) = %d; want %d", tt.a, tt.b, got, tt.expected)
            }
        })
    }
}

func TestDivide(t *testing.T) {
    t.Run("正常除法", func(t *testing.T) {
        result, err := Divide(10, 2)
        if err != nil {
            t.Errorf("Divide(10, 2) 返回错误: %v", err)
        }
        if result != 5 {
            t.Errorf("Divide(10, 2) = %f; want 5", result)
        }
    })

    t.Run("除以零", func(t *testing.T) {
        _, err := Divide(10, 0)
        if err == nil {
            t.Error("Divide(10, 0) 应该返回错误")
        }
    })
}

func BenchmarkAdd(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Add(1, 2)
    }
}

func BenchmarkMultiply(b *testing.B) {
    for i := 0; i < b.N; i++ {
        Multiply(3, 4)
    }
}
```

### 示例2：HTTP处理器测试
```go
package main

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
)

type Response struct {
    Message string `json:"message"`
}

func HelloHandler(w http.ResponseWriter, r *http.Request) {
    resp := Response{Message: "Hello, World!"}
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(resp)
}

func TestHelloHandler(t *testing.T) {
    req, err := http.NewRequest("GET", "/hello", nil)
    if err != nil {
        t.Fatal(err)
    }

    rr := httptest.NewRecorder()
    handler := http.HandlerFunc(HelloHandler)
    handler.ServeHTTP(rr, req)

    if status := rr.Code; status != http.StatusOK {
        t.Errorf("处理器返回错误状态码: got %v want %v", status, http.StatusOK)
    }

    expected := `{"message":"Hello, World!"}` + "\n"
    if rr.Body.String() != expected {
        t.Errorf("处理器返回错误内容: got %v want %v", rr.Body.String(), expected)
    }
}
```

## 练习题

### 练习1：基础测试
编写一个函数`Max(a, b int) int`返回两个整数中的最大值，并编写完整的测试用例，包括正常情况和边界情况。

### 练习2：表驱动测试
编写一个函数`IsPalindrome(s string) bool`判断字符串是否为回文，使用表驱动测试覆盖以下情况：
- 空字符串
- 单个字符
- 奇数长度回文
- 偶数长度回文
- 非回文字符串

### 练习3：基准测试
编写两个函数实现字符串反转：
1. `ReverseLoop(s string) string`：使用循环
2. `ReverseBuilder(s string) string`：使用strings.Builder

编写基准测试比较两种实现的性能。

### 练习4：HTTP测试
编写一个简单的HTTP处理器，返回当前时间，并编写测试验证：
- 状态码为200
- Content-Type为application/json
- 响应体包含有效的时间格式

## 参考资源
- [Go测试官方文档](https://go.dev/doc/tutorial/add-a-test)
- [Go测试包文档](https://pkg.go.dev/testing)
- [Go测试最佳实践](https://go.dev/blog/subtests)
- [Go基准测试](https://pkg.go.dev/testing#hdr-Benchmarks)

## 下一课预告
下一课我们将学习数据结构，包括数组、切片、映射和字符串处理。
