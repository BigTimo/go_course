# 第二课：开发环境搭建

## 前置知识
- 第01章：Go语言简介

## 学习目标
- 学会安装Go语言环境
- 理解GOPATH和GOROOT的概念
- 配置开发工具
- 编写并运行第一个完整的Go程序

## 1. 安装Go语言

### 1.1 macOS安装

#### 方法一：官方安装包
1. 访问 https://golang.org/dl/
2. 下载macOS安装包（.pkg文件）
3. 双击安装包，按照提示完成安装

#### 方法二：使用Homebrew
```bash
# 安装Homebrew（如果未安装）
/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# 安装Go
brew install go

# 验证安装
go version
```

### 1.2 Linux安装

#### Ubuntu/Debian
```bash
# 更新包列表
sudo apt update

# 安装Go
sudo apt install golang-go

# 或者下载最新版本
wget https://golang.org/dl/go1.21.0.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz

# 添加到PATH
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
```

#### CentOS/RHEL
```bash
# 下载Go
wget https://golang.org/dl/go1.21.0.linux-amd64.tar.gz

# 解压到/usr/local
sudo tar -C /usr/local -xzf go1.21.0.linux-amd64.tar.gz

# 添加到PATH
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc
```

### 1.3 Windows安装
1. 访问 https://golang.org/dl/
2. 下载Windows安装包（.msi文件）
3. 双击安装包，按照提示完成安装
4. 安装程序会自动配置环境变量

### 1.4 验证安装
```bash
# 检查Go版本
go version

# 查看Go环境信息
go env

# 查看特定环境变量
go env GOPATH
go env GOROOT
```

## 2. 理解GOPATH和GOROOT

### 2.1 GOROOT
GOROOT是Go语言的安装目录，包含Go的标准库和工具链。

```bash
# 查看GOROOT
go env GOROOT

# 典型路径
# macOS: /usr/local/go
# Linux: /usr/local/go
# Windows: C:\Go
```

### 2.2 GOPATH
GOPATH是Go语言的工作空间，用于存放：
- 源代码
- 编译后的二进制文件
- 依赖包

```bash
# 查看GOPATH
go env GOPATH

# 默认路径
# macOS/Linux: ~/go
# Windows: %USERPROFILE%\go
```

### 2.3 GOPATH目录结构
```
$GOPATH/
├── bin/          # 可执行文件
├── pkg/          # 编译后的包文件
└── src/          # 源代码目录
    └── github.com/
        └── username/
            └── project/
```

### 2.4 配置GOPATH
```bash
# 设置GOPATH（临时）
export GOPATH=$HOME/mygo

# 设置GOPATH（永久）
echo 'export GOPATH=$HOME/mygo' >> ~/.bashrc
source ~/.bashrc
```

## 3. Go Modules（推荐）

从Go 1.11开始，Go引入了Modules机制，用于管理依赖。

### 3.1 初始化模块
```bash
# 创建项目目录
mkdir myproject
cd myproject

# 初始化模块
go mod init github.com/username/myproject
```

### 3.2 go.mod文件
```go
// go.mod
module github.com/username/myproject

go 1.21
```

### 3.3 添加依赖
```bash
# 添加依赖
go get github.com/gin-gonic/gin

# 整理依赖
go mod tidy

# 查看依赖
go list -m all
```

## 4. 开发工具配置

### 4.1 VSCode配置

#### 安装VSCode
1. 访问 https://code.visualstudio.com/
2. 下载并安装VSCode

#### 安装Go扩展
1. 打开VSCode
2. 按 `Cmd+Shift+X`（macOS）或 `Ctrl+Shift+X`（Windows/Linux）
3. 搜索 "Go"
4. 安装 "Go" 扩展（由Google开发）

#### 配置Go扩展
```json
// settings.json
{
    "go.useLanguageServer": true,
    "go.lintTool": "golangci-lint",
    "go.lintOnSave": "package",
    "go.formatTool": "goimports",
    "go.autocompleteUnimportedPackages": true,
    "go.gotoSymbol.includeGoroot": true,
    "go.gotoSymbol.includeImports": true
}
```

#### 安装工具
```bash
# 安装Go工具
go install golang.org/x/tools/gopls@latest
go install github.com/go-delve/delve/cmd/dlv@latest
go install golang.org/x/tools/cmd/goimports@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

### 4.2 GoLand配置
1. 下载并安装GoLand（https://www.jetbrains.com/go/）
2. 配置GOROOT和GOPATH
3. 配置代码风格和格式化工具

## 5. 第一个完整的Go项目

### 5.1 创建项目结构
```bash
# 创建项目目录
mkdir -p ~/go/src/hello
cd ~/go/src/hello

# 或者使用Go Modules
mkdir hello
cd hello
go mod init hello
```

### 5.2 编写代码
```go
// main.go
package main

import (
    "fmt"
    "os"
)

func main() {
    // 获取命令行参数
    args := os.Args
    
    if len(args) < 2 {
        fmt.Println("用法: hello <名字>")
        os.Exit(1)
    }
    
    name := args[1]
    fmt.Printf("你好, %s!\n", name)
    fmt.Println("欢迎来到Go语言的世界！")
}
```

### 5.3 运行程序
```bash
# 直接运行
go run main.go 世界

# 编译后运行
go build -o hello
./hello 世界

# 交叉编译
GOOS=linux GOARCH=amd64 go build -o hello-linux
GOOS=windows GOARCH=amd64 go build -o hello.exe
```

## 6. Go命令行工具

### 6.1 常用命令
```bash
# 编译并运行
go run main.go

# 编译
go build -o myapp

# 安装
go install

# 测试
go test ./...

# 格式化代码
go fmt ./...

# 检查代码
go vet ./...

# 下载依赖
go get package

# 整理依赖
go mod tidy

# 查看文档
go doc fmt.Println
```

### 6.2 代码格式化
```bash
# 格式化单个文件
go fmt main.go

# 格式化整个包
go fmt ./...

# 使用goimports（推荐）
goimports -w main.go
```

### 6.3 代码检查
```bash
# 静态分析
go vet ./...

# 使用golangci-lint（推荐）
golangci-lint run
```

## 7. 调试工具

### 7.1 Delve调试器
```bash
# 安装Delve
go install github.com/go-delve/delve/cmd/dlv@latest

# 调试程序
dlv debug main.go

# 调试命令
# (dlv) break main.main    # 设置断点
# (dlv) continue           # 继续执行
# (dlv) next               # 下一行
# (dlv) step               # 步入
# (dlv) print variable     # 打印变量
# (dlv) quit               # 退出
```

### 7.2 VSCode调试
1. 打开VSCode调试面板
2. 创建launch.json配置
3. 设置断点并启动调试

```json
// .vscode/launch.json
{
    "version": "0.2.0",
    "configurations": [
        {
            "name": "Launch",
            "type": "go",
            "request": "launch",
            "mode": "auto",
            "program": "${workspaceFolder}",
            "env": {},
            "args": []
        }
    ]
}
```

## 课后练习

### 练习1：环境验证
编写一个程序，输出以下信息：
- Go版本
- GOPATH路径
- GOROOT路径
- 当前操作系统和架构

### 练习2：命令行工具
编写一个简单的命令行计算器，支持加减乘除运算。

```bash
# 用法示例
calc 10 + 5    # 输出: 15
calc 20 - 8    # 输出: 12
calc 6 * 7     # 输出: 42
calc 100 / 3   # 输出: 33.333...
```

### 练习3：模块初始化
创建一个新的Go模块，添加一个外部依赖（如颜色输出库），并编写一个彩色输出的程序。

## 参考资源
- [Go安装指南](https://golang.org/doc/install)
- [Go环境变量](https://golang.org/doc/install/source#environment)
- [Go Modules文档](https://golang.org/ref/mod)
- [VSCode Go扩展](https://marketplace.visualstudio.com/items?itemName=golang.Go)

## 下一课预告
下一课我们将学习Go语言的基础语法，包括变量、常量、数据类型和运算符。