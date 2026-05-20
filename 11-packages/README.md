# 第十一课：包和模块

## 前置知识
- 第10章：泛型

## 学习目标
- 掌握包的创建和使用
- 理解Go Modules
- 学会管理依赖
- 掌握包的可见性规则
- 理解init函数的执行顺序

## 1. 包的基本概念

### 1.1 什么是包
包是Go语言中代码组织的基本单位。每个.go文件必须属于一个包。

### 1.2 包的声明
```go
package mypackage // 包声明，必须在文件开头
```

### 1.3 包的导入
```go
import "fmt"                        // 标准库
import "github.com/gin-gonic/gin"  // 第三方包

// 批量导入
import (
    "fmt"
    "os"
    "strings"
)

// 别名导入
import (
    f "fmt"
    myos "os"
)

// 匿名导入（只执行init函数）
import _ "github.com/go-sql-driver/mysql"
```

## 2. 包的可见性

### 2.1 导出规则
```go
package mypackage

// 导出的标识符（首字母大写）
var PublicVar = "public"
func PublicFunc() string { return "public" }
type PublicStruct struct {
    Name string // 导出字段
    age  int    // 未导出字段
}

// 未导出的标识符（首字母小写）
var privateVar = "private"
func privateFunc() string { return "private" }
```

### 2.2 访问控制
```go
package main

import "mypackage"

func main() {
    fmt.Println(mypackage.PublicVar)  // 可以访问
    // fmt.Println(mypackage.privateVar) // 编译错误，无法访问
}
```

## 3. Go Modules进阶

> **前置知识**：Go Modules的基础用法（go mod init、go get、go mod tidy）已在第02章（开发环境搭建）中介绍。本章介绍高级模块管理概念。

### 3.1 版本管理
```bash
# 添加指定版本
go get github.com/gin-gonic/gin@v1.9.1

# 添加最新版本
go get github.com/gin-gonic/gin@latest

# 更新到最新补丁版本
go get -u=patch github.com/gin-gonic/gin

# 更新所有依赖
go get -u ./...

# 查看可用版本
go list -m -versions github.com/gin-gonic/gin
```

### 3.2 replace指令
当需要使用本地模块或fork版本时，可以使用replace指令。

```go
// go.mod
module myproject

go 1.21

require (
    github.com/some/module v1.0.0
)

// 使用本地路径替换
replace github.com/some/module => ../local-module

// 使用其他版本替换
replace github.com/some/module v1.0.0 => github.com/fork/module v1.0.1
```

### 3.3 私有模块
```bash
# 设置私有模块代理
go env GOPRIVATE=github.com/mycompany/*

# 或者设置多个私有域名
go env GOPRIVATE=github.com/mycompany/*,gitlab.com/myteam/*

# 设置认证
git config --global url."git@github.com:".insteadOf "https://github.com/"
```

### 3.4 go.sum文件
go.sum文件记录了依赖的哈希值，用于验证依赖的完整性。

```bash
# 验证依赖完整性
go mod verify

# 清理未使用的依赖
go mod tidy
```

## 4. 包的组织结构

### 4.1 推荐的项目结构
```
myproject/
├── go.mod
├── go.sum
├── main.go
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── handler/
│   │   ├── user.go
│   │   └── product.go
│   ├── service/
│   │   ├── user.go
│   │   └── product.go
│   └── repository/
│       ├── user.go
│       └── product.go
├── pkg/
│   ├── utils/
│   │   └── helper.go
│   └── config/
│       └── config.go
└── api/
    └── openapi.yaml
```

### 4.2 internal包
internal包中的代码只能被其父目录及父目录的子目录中的代码导入。

```
myproject/
├── internal/
│   └── config/
│       └── config.go  // 只能被myproject下的包导入
└── cmd/
    └── server/
        └── main.go    // 可以导入internal/config
```

## 5. init函数

### 5.1 init函数执行顺序
```go
package main

import "fmt"

func init() {
    fmt.Println("main包的init函数")
}

func main() {
    fmt.Println("main函数")
}

// 输出:
// main包的init函数
// main函数
```

### 5.2 包的init函数执行顺序
```go
// a/a.go
package a

import "fmt"

func init() {
    fmt.Println("包a的init函数")
}

// b/b.go
package b

import (
    "fmt"
    "myproject/a"
)

func init() {
    fmt.Println("包b的init函数")
}

// main.go
package main

import (
    "fmt"
    "myproject/b"
)

func init() {
    fmt.Println("main包的init函数")
}

func main() {
    fmt.Println("main函数")
}

// 输出:
// 包a的init函数
// 包b的init函数
// main包的init函数
// main函数
```

### 5.3 多个init函数
```go
package main

import "fmt"

func init() {
    fmt.Println("第一个init")
}

func init() {
    fmt.Println("第二个init")
}

func main() {
    fmt.Println("main函数")
}

// 输出:
// 第一个init
// 第二个init
// main函数
```

## 6. 创建自己的包

### 6.1 创建包
```go
// mathutil/mathutil.go
package mathutil

// Add 两数相加
func Add(a, b int) int {
    return a + b
}

// Subtract 两数相减
func Subtract(a, b int) int {
    return a - b
}

// Max 返回较大值
func Max(a, b int) int {
    if a > b {
        return a
    }
    return b
}
```

### 6.2 使用自定义包
```go
package main

import (
    "fmt"
    "myproject/mathutil"
)

func main() {
    fmt.Println(mathutil.Add(10, 20))      // 30
    fmt.Println(mathutil.Subtract(20, 10)) // 10
    fmt.Println(mathutil.Max(10, 20))      // 20
}
```

## 7. 包的文档

### 7.1 包注释
```go
// Package mathutil 提供了常用的数学工具函数。
//
// 这个包包含了基本的数学运算和工具函数，
// 适用于日常开发中的数学计算需求。
package mathutil
```

### 7.2 函数注释
```go
// Add 将两个整数相加并返回结果。
//
// 参数:
//   - a: 第一个加数
//   - b: 第二个加数
//
// 返回:
//   - 两数之和
func Add(a, b int) int {
    return a + b
}
```

### 7.3 查看文档
```bash
# 查看包文档
go doc mathutil

# 查看函数文档
go doc mathutil.Add

# 启动文档服务器
godoc -http=:8080
```

## 8. 代码示例

### 8.1 配置包
```go
// config/config.go
package config

import (
    "encoding/json"
    "os"
)

type Config struct {
    Server   ServerConfig   `json:"server"`
    Database DatabaseConfig `json:"database"`
}

type ServerConfig struct {
    Host string `json:"host"`
    Port int    `json:"port"`
}

type DatabaseConfig struct {
    Host     string `json:"host"`
    Port     int    `json:"port"`
    User     string `json:"user"`
    Password string `json:"password"`
    DBName   string `json:"dbname"`
}

var globalConfig *Config

func Load(filename string) error {
    data, err := os.ReadFile(filename)
    if err != nil {
        return err
    }

    globalConfig = &Config{}
    return json.Unmarshal(data, globalConfig)
}

func Get() *Config {
    return globalConfig
}

func init() {
    // 默认配置
    globalConfig = &Config{
        Server: ServerConfig{
            Host: "localhost",
            Port: 8080,
        },
    }
}
```

### 8.2 工具包
```go
// utils/string.go
package utils

import (
    "crypto/md5"
    "fmt"
    "strings"
)

// Reverse 反转字符串
func Reverse(s string) string {
    runes := []rune(s)
    for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
        runes[i], runes[j] = runes[j], runes[i]
    }
    return string(runes)
}

// MD5 计算字符串的MD5值
func MD5(s string) string {
    hash := md5.Sum([]byte(s))
    return fmt.Sprintf("%x", hash)
}

// CamelToSnake 驼峰转下划线
func CamelToSnake(s string) string {
    var result strings.Builder
    for i, r := range s {
        if i > 0 && r >= 'A' && r <= 'Z' {
            result.WriteRune('_')
        }
        result.WriteRune(r)
    }
    return strings.ToLower(result.String())
}
```

## 课后练习

### 练习1：创建工具包
创建一个字符串工具包，包含常用的字符串处理函数。

### 练习2：模块初始化
创建一个Go模块，使用多个包，并验证init函数的执行顺序。

### 练习3：依赖管理
创建一个项目，添加几个第三方依赖，练习使用go mod命令管理依赖。

### 练习4：包文档
为你创建的包添加完整的文档注释，使用go doc查看文档效果。

## 参考资源
- [Go Modules文档](https://golang.org/ref/mod)
- [Go包文档](https://golang.org/doc/effective_go#package-names)
- [Go包设计](https://go.dev/blog/package-names)

## 下一课预告
下一课我们将学习错误处理，包括error接口、自定义错误和panic/recover。
