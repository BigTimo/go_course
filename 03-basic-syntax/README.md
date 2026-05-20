# 第三课：基础语法

## 前置知识
- 第02章：开发环境搭建

## 学习目标
- 掌握Go程序的基本结构
- 学会使用变量和常量
- 理解Go的数据类型
- 掌握运算符的使用
- 学会格式化输出

## 1. 程序结构

### 1.1 包声明
每个Go程序都由包组成，程序的入口是`main`包的`main`函数。

```go
package main  // 声明主包
```

### 1.2 导入包
使用`import`语句导入标准库或第三方包。

```go
import "fmt"                    // 导入单个包
import "os"                     // 导入另一个包

// 批量导入
import (
    "fmt"
    "os"
    "time"
)
```

### 1.3 主函数
程序的入口点是`main`函数。

```go
func main() {
    // 程序从这里开始执行
}
```

### 1.4 完整示例
```go
// hello.go
package main

import "fmt"

func main() {
    fmt.Println("Hello, Go!")
}
```

## 2. 变量

### 2.1 变量声明

#### 使用var关键字
```go
var name string        // 声明字符串变量
var age int            // 声明整数变量
var height float64     // 声明浮点数变量
var isActive bool      // 声明布尔变量

// 同时声明多个变量
var (
    firstName string
    lastName  string
    age       int
)
```

#### 短变量声明（推荐）
```go
name := "张三"          // 自动推断类型为string
age := 25              // 自动推断类型为int
height := 175.5        // 自动推断类型为float64
isActive := true       // 自动推断类型为bool
```

#### 变量初始化
```go
var name string = "张三"  // 显式指定类型
var age = 25              // 自动推断类型
name := "张三"            // 短变量声明
```

### 2.2 变量命名规则
- 以字母或下划线开头
- 可以包含字母、数字和下划线
- 区分大小写
- 不能使用Go关键字

```go
// 合法的变量名
name := "张三"
_age := 25
firstName := "张"
myName1 := "三"

// 非法的变量名
// 1name := "张"    // 不能以数字开头
// my-name := "张"  // 不能包含连字符
// class := "一班"  // 不能使用关键字
```

### 2.3 零值
Go中变量声明后会有默认零值：

```go
var i int        // 0
var f float64    // 0.0
var b bool       // false
var s string     // ""
```

### 2.4 类型转换
```go
// 数值类型转换
var i int = 42
var f float64 = float64(i)
var u uint = uint(f)

// 字符串和数值转换
import "strconv"

s := "123"
i, err := strconv.Atoi(s)      // 字符串转整数
s = strconv.Itoa(i)            // 整数转字符串

f, err := strconv.ParseFloat("3.14", 64)  // 字符串转浮点数
s = strconv.FormatFloat(f, 'f', 2, 64)    // 浮点数转字符串
```

## 3. 常量

### 3.1 常量声明
```go
const Pi = 3.14159265358979323846
const E = 2.71828182845904523536

// 批量声明
const (
    StatusOK = 200
    StatusNotFound = 404
    StatusError = 500
)
```

### 3.2 iota枚举
```go
const (
    Sunday = iota    // 0
    Monday           // 1
    Tuesday          // 2
    Wednesday        // 3
    Thursday         // 4
    Friday           // 5
    Saturday         // 6
)

// 跳过某些值
const (
    _  = iota  // 0
    KB = 1 << (10 * iota)  // 1 << 10 = 1024
    MB                          // 1 << 20
    GB                          // 1 << 30
    TB                          // 1 << 40
)
```

## 4. 数据类型

### 4.1 布尔类型
```go
var isActive bool = true
var hasPermission bool = false

// 布尔运算
result := isActive && hasPermission  // 逻辑与
result = isActive || hasPermission   // 逻辑或
result = !isActive                   // 逻辑非
```

### 4.2 整数类型
```go
// 有符号整数
var i8 int8 = 127           // -128 到 127
var i16 int16 = 32767       // -32768 到 32767
var i32 int32 = 2147483647  // -2147483648 到 2147483647
var i64 int64 = 9223372036854775807

// 无符号整数
var u8 uint8 = 255          // 0 到 255
var u16 uint16 = 65535      // 0 到 65535
var u32 uint32 = 4294967295 // 0 到 4294967295
var u64 uint64 = 18446744073709551615

// 特殊整数类型
var b byte = 255            // 等同于uint8
var r rune = 'A'            // 等同于int32，表示Unicode码点
var i int = 100             // 平台相关，32或64位
var u uint = 100            // 平台相关，32或64位
```

### 4.3 浮点数类型
```go
var f32 float32 = 3.14
var f64 float64 = 3.141592653589793

// 科学计数法
var e float64 = 1.23e4      // 12300
var e2 float64 = 1.23E-4    // 0.000123
```

### 4.4 复数类型
```go
var c1 complex64 = 1 + 2i
var c2 complex128 = complex(1, 2)

// 获取实部和虚部
real := real(c1)    // 1
imag := imag(c1)    // 2
```

### 4.5 字符串类型
```go
// 字符串声明
var s1 string = "Hello, 世界"
s2 := "Hello, Go"

// 字符串是不可变的
// s1[0] = 'h'  // 错误：字符串是不可变的

// 字符串长度
length := len(s1)  // 字节数
runeCount := utf8.RuneCountInString(s1)  // 字符数

// 字符串操作
import "strings"

contains := strings.Contains(s1, "世界")      // true
index := strings.Index(s1, "Go")              // -1
upper := strings.ToUpper(s1)                  // 转大写
lower := strings.ToLower(s1)                  // 转小写
trim := strings.TrimSpace("  Hello  ")       // 去除空格
split := strings.Split("a,b,c", ",")         // 分割
join := strings.Join([]string{"a", "b"}, "-") // 连接
replace := strings.Replace("aab", "a", "b", 1) // 替换
```

### 4.6 字符和字节
```go
// 字节(byte)
var b byte = 'A'  // ASCII码65

// 字符(rune)
var r rune = '中'  // Unicode码点

// 遍历字符串
s := "Hello, 世界"

// 按字节遍历
for i := 0; i < len(s); i++ {
    fmt.Printf("%x ", s[i])
}

// 按字符遍历
for i, r := range s {
    fmt.Printf("%d: %c\n", i, r)
}
```

## 5. 运算符

### 5.1 算术运算符
```go
a, b := 10, 3

sum := a + b        // 13
diff := a - b       // 7
product := a * b    // 30
quotient := a / b   // 3（整数除法）
remainder := a % b  // 1（取模）

// 浮点数除法
f := float64(a) / float64(b)  // 3.333...
```

### 5.2 比较运算符
```go
a, b := 10, 20

eq := a == b    // false（等于）
ne := a != b    // true（不等于）
lt := a < b     // true（小于）
le := a <= b    // true（小于等于）
gt := a > b     // false（大于）
ge := a >= b    // false（大于等于）
```

### 5.3 逻辑运算符
```go
a, b := true, false

and := a && b   // false（逻辑与）
or := a || b    // true（逻辑或）
not := !a       // false（逻辑非）
```

### 5.4 位运算符
```go
a, b := 0b1010, 0b1100  // 二进制

and := a & b    // 0b1000（按位与）
or := a | b     // 0b1110（按位或）
xor := a ^ b    // 0b0110（按位异或）
not := ^a       // 按位取反
lsh := a << 2   // 左移2位
rsh := a >> 2   // 右移2位
```

### 5.5 赋值运算符
```go
a := 10

a += 5   // a = a + 5
a -= 3   // a = a - 3
a *= 2   // a = a * 2
a /= 4   // a = a / 4
a %= 3   // a = a % 3

a <<= 2  // a = a << 2
a >>= 1  // a = a >> 1
a &= 0xf // a = a & 0xf
a |= 0x1 // a = a | 0x1
a ^= 0x2 // a = a ^ 0x2
```

## 6. 格式化输出

### 6.1 fmt包常用函数
```go
import "fmt"

// Print和Println
fmt.Print("Hello")        // 不换行
fmt.Println("Hello")      // 自动换行

// Printf格式化输出
name := "张三"
age := 25
fmt.Printf("姓名: %s, 年龄: %d\n", name, age)

// Sprintf格式化字符串
s := fmt.Sprintf("姓名: %s, 年龄: %d", name, age)
```

### 6.2 格式化占位符
```go
// 整数
fmt.Printf("%d\n", 42)          // 十进制: 42
fmt.Printf("%b\n", 42)          // 二进制: 101010
fmt.Printf("%o\n", 42)          // 八进制: 52
fmt.Printf("%x\n", 42)          // 十六进制: 2a
fmt.Printf("%X\n", 42)          // 十六进制大写: 2A
fmt.Printf("%c\n", 65)          // 字符: A
fmt.Printf("%U\n", '世')        // Unicode: U+4E16

// 浮点数
fmt.Printf("%f\n", 3.14)        // 默认精度: 3.140000
fmt.Printf("%.2f\n", 3.14)      // 两位小数: 3.14
fmt.Printf("%e\n", 123456.789)  // 科学计数法: 1.234568e+05
fmt.Printf("%E\n", 123456.789)  // 科学计数法大写: 1.234568E+05

// 字符串
fmt.Printf("%s\n", "Hello")     // 字符串: Hello
fmt.Printf("%q\n", "Hello")     // 带引号: "Hello"
fmt.Printf("%x\n", "Hello")     // 十六进制: 48656c6c6f
fmt.Printf("%X\n", "Hello")     // 十六进制大写: 48656C6C6F

// 布尔
fmt.Printf("%t\n", true)        // 布尔: true
fmt.Printf("%t\n", false)       // 布尔: false

// 指针
fmt.Printf("%p\n", &name)       // 指针地址: 0xc000010230

// 宽度和精度
fmt.Printf("%10d\n", 42)        // 宽度10: "        42"
fmt.Printf("%-10d\n", 42)       // 左对齐: "42        "
fmt.Printf("%010d\n", 42)       // 零填充: "0000000042"
fmt.Printf("%.2f\n", 3.14159)   // 精度2: "3.14"
```

## 7. 代码示例

### 7.1 变量和常量示例
```go
package main

import "fmt"

// 常量
const (
    Pi = 3.14159265358979323846
    E  = 2.71828182845904523536
)

func main() {
    // 变量声明
    var name string = "张三"
    age := 25
    height := 175.5
    isActive := true

    // 输出变量
    fmt.Printf("姓名: %s\n", name)
    fmt.Printf("年龄: %d\n", age)
    fmt.Printf("身高: %.1f\n", height)
    fmt.Printf("状态: %t\n", isActive)

    // 使用常量
    fmt.Printf("圆周率: %.4f\n", Pi)
    fmt.Printf("自然常数: %.4f\n", E)
}
```

### 7.2 类型转换示例
```go
package main

import (
    "fmt"
    "strconv"
)

func main() {
    // 数值类型转换
    var i int = 42
    var f float64 = float64(i)
    var u uint = uint(f)

    fmt.Printf("int: %d\n", i)
    fmt.Printf("float64: %.2f\n", f)
    fmt.Printf("uint: %d\n", u)

    // 字符串和数值转换
    s := "123"
    num, err := strconv.Atoi(s)
    if err != nil {
        fmt.Println("转换错误:", err)
        return
    }
    fmt.Printf("字符串转整数: %d\n", num)

    // 整数转字符串
    str := strconv.Itoa(num)
    fmt.Printf("整数转字符串: %s\n", str)

    // 浮点数转换
    fStr := "3.14"
    fNum, err := strconv.ParseFloat(fStr, 64)
    if err != nil {
        fmt.Println("转换错误:", err)
        return
    }
    fmt.Printf("字符串转浮点数: %.2f\n", fNum)
}
```

### 7.3 运算符示例
```go
package main

import "fmt"

func main() {
    a, b := 10, 3

    // 算术运算符
    fmt.Printf("a + b = %d\n", a+b)
    fmt.Printf("a - b = %d\n", a-b)
    fmt.Printf("a * b = %d\n", a*b)
    fmt.Printf("a / b = %d\n", a/b)
    fmt.Printf("a %% b = %d\n", a%b)

    // 比较运算符
    fmt.Printf("a == b: %t\n", a == b)
    fmt.Printf("a != b: %t\n", a != b)
    fmt.Printf("a < b: %t\n", a < b)
    fmt.Printf("a > b: %t\n", a > b)

    // 逻辑运算符
    x, y := true, false
    fmt.Printf("x && y: %t\n", x && y)
    fmt.Printf("x || y: %t\n", x || y)
    fmt.Printf("!x: %t\n", !x)

    // 位运算符
    c, d := 0b1010, 0b1100
    fmt.Printf("c & d = %04b\n", c&d)
    fmt.Printf("c | d = %04b\n", c|d)
    fmt.Printf("c ^ d = %04b\n", c^d)
    fmt.Printf("c << 2 = %04b\n", c<<2)
    fmt.Printf("c >> 2 = %04b\n", c>>2)
}
```

## 课后练习

### 练习1：个人信息
编写一个程序，声明变量存储你的个人信息（姓名、年龄、身高、爱好），并格式化输出。

### 练习2：温度转换
编写一个程序，将摄氏温度转换为华氏温度。
公式：F = C × 9/5 + 32

### 练习3：计算圆的面积和周长
编写一个程序，根据半径计算圆的面积和周长。
- 面积 = π × r²
- 周长 = 2 × π × r

### 练习4：位运算练习
编写一个程序，演示位运算的各种操作，并解释结果。

## 参考资源
- [Go语言规范 - 类型](https://golang.org/ref/spec#Types)
- [Go语言规范 - 运算符](https://golang.org/ref/spec#Operators)
- [fmt包文档](https://pkg.go.dev/fmt)
- [strconv包文档](https://pkg.go.dev/strconv)

## 下一课预告
下一课我们将学习流程控制，包括条件语句、循环语句和跳转语句。