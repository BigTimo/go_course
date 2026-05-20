# 第十二课：文件操作

## 前置知识
- 第11章：包和模块

## 学习目标
- 掌握文件的读写操作
- 学会目录操作
- 理解JSON处理
- 掌握CSV处理

## 1. 文件读取

### 1.1 读取整个文件
```go
import "os"

func main() {
    data, err := os.ReadFile("test.txt")
    if err != nil {
        fmt.Println("错误:", err)
        return
    }
    fmt.Println(string(data))
}
```

### 1.2 逐行读取
```go
import (
    "bufio"
    "os"
)

func main() {
    file, err := os.Open("test.txt")
    if err != nil {
        fmt.Println("错误:", err)
        return
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        fmt.Println(scanner.Text())
    }

    if err := scanner.Err(); err != nil {
        fmt.Println("读取错误:", err)
    }
}
```

### 1.3 带缓冲读取
```go
import (
    "bufio"
    "os"
)

func main() {
    file, err := os.Open("test.txt")
    if err != nil {
        fmt.Println("错误:", err)
        return
    }
    defer file.Close()

    reader := bufio.NewReader(file)
    for {
        line, err := reader.ReadString('\n')
        if err != nil {
            break
        }
        fmt.Print(line)
    }
}
```

## 2. 文件写入

### 2.1 写入整个文件
```go
import "os"

func main() {
    data := []byte("Hello, Go!\n")
    err := os.WriteFile("output.txt", data, 0644)
    if err != nil {
        fmt.Println("错误:", err)
        return
    }
    fmt.Println("写入成功")
}
```

### 2.2 追加写入
```go
import "os"

func main() {
    file, err := os.OpenFile("output.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    if err != nil {
        fmt.Println("错误:", err)
        return
    }
    defer file.Close()

    _, err = file.WriteString("追加的内容\n")
    if err != nil {
        fmt.Println("写入错误:", err)
    }
}
```

### 2.3 带缓冲写入
```go
import (
    "bufio"
    "os"
)

func main() {
    file, err := os.Create("output.txt")
    if err != nil {
        fmt.Println("错误:", err)
        return
    }
    defer file.Close()

    writer := bufio.NewWriter(file)
    for i := 0; i < 10; i++ {
        writer.WriteString(fmt.Sprintf("第 %d 行\n", i))
    }
    writer.Flush() // 刷新缓冲区
}
```

## 3. 文件信息

### 3.1 获取文件信息
```go
import (
    "fmt"
    "os"
)

func main() {
    info, err := os.Stat("test.txt")
    if err != nil {
        if os.IsNotExist(err) {
            fmt.Println("文件不存在")
        } else {
            fmt.Println("错误:", err)
        }
        return
    }

    fmt.Println("文件名:", info.Name())
    fmt.Println("大小:", info.Size(), "字节")
    fmt.Println("权限:", info.Mode())
    fmt.Println("修改时间:", info.ModTime())
    fmt.Println("是否是目录:", info.IsDir())
}
```

### 3.2 检查文件是否存在
```go
func fileExists(filename string) bool {
    _, err := os.Stat(filename)
    return !os.IsNotExist(err)
}
```

## 4. 目录操作

### 4.1 创建目录
```go
import "os"

func main() {
    // 创建单级目录
    err := os.Mkdir("testdir", 0755)
    if err != nil {
        fmt.Println("错误:", err)
    }

    // 创建多级目录
    err = os.MkdirAll("testdir/subdir/deep", 0755)
    if err != nil {
        fmt.Println("错误:", err)
    }
}
```

### 4.2 读取目录
```go
import (
    "fmt"
    "os"
)

func main() {
    entries, err := os.ReadDir(".")
    if err != nil {
        fmt.Println("错误:", err)
        return
    }

    for _, entry := range entries {
        info, _ := entry.Info()
        fmt.Printf("%-20s %d bytes %s\n", entry.Name(), info.Size(), info.ModTime())
    }
}
```

### 4.3 遍历目录树
```go
import (
    "fmt"
    "os"
    "path/filepath"
)

func main() {
    filepath.Walk(".", func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }
        fmt.Printf("%s (%d bytes)\n", path, info.Size())
        return nil
    })
}
```

### 4.4 删除目录
```go
import "os"

func main() {
    // 删除单个文件或空目录
    err := os.Remove("test.txt")

    // 删除目录及其所有内容
    err = os.RemoveAll("testdir")
}
```

## 5. JSON处理

### 5.1 JSON编码
```go
import (
    "encoding/json"
    "fmt"
)

type Person struct {
    Name    string `json:"name"`
    Age     int    `json:"age"`
    Email   string `json:"email,omitempty"`
    Address string `json:"-"`
}

func main() {
    p := Person{Name: "张三", Age: 25, Email: "test@example.com"}
    data, err := json.Marshal(p)
    if err != nil {
        fmt.Println("错误:", err)
        return
    }
    fmt.Println(string(data))
    // {"name":"张三","age":25,"email":"test@example.com"}
}
```

### 5.2 JSON缩进输出
```go
func main() {
    p := Person{Name: "张三", Age: 25}
    data, err := json.MarshalIndent(p, "", "  ")
    if err != nil {
        fmt.Println("错误:", err)
        return
    }
    fmt.Println(string(data))
}
```

### 5.3 JSON解码
```go
func main() {
    jsonStr := `{"name":"张三","age":25}`
    var p Person
    err := json.Unmarshal([]byte(jsonStr), &p)
    if err != nil {
        fmt.Println("错误:", err)
        return
    }
    fmt.Printf("%+v\n", p)
}
```

### 5.4 JSON文件读写
```go
func writeJSON(filename string, data interface{}) error {
    file, err := os.Create(filename)
    if err != nil {
        return err
    }
    defer file.Close()

    encoder := json.NewEncoder(file)
    encoder.SetIndent("", "  ")
    return encoder.Encode(data)
}

func readJSON(filename string, data interface{}) error {
    file, err := os.Open(filename)
    if err != nil {
        return err
    }
    defer file.Close()

    decoder := json.NewDecoder(file)
    return decoder.Decode(data)
}
```

## 6. CSV处理

### 6.1 读取CSV
```go
import (
    "encoding/csv"
    "os"
)

func main() {
    file, err := os.Open("data.csv")
    if err != nil {
        fmt.Println("错误:", err)
        return
    }
    defer file.Close()

    reader := csv.NewReader(file)
    records, err := reader.ReadAll()
    if err != nil {
        fmt.Println("读取错误:", err)
        return
    }

    for _, row := range records {
        fmt.Println(row)
    }
}
```

### 6.2 写入CSV
```go
import (
    "encoding/csv"
    "os"
)

func main() {
    file, err := os.Create("output.csv")
    if err != nil {
        fmt.Println("错误:", err)
        return
    }
    defer file.Close()

    writer := csv.NewWriter(file)
    defer writer.Flush()

    records := [][]string{
        {"姓名", "年龄", "城市"},
        {"张三", "25", "北京"},
        {"李四", "30", "上海"},
    }

    for _, record := range records {
        err := writer.Write(record)
        if err != nil {
            fmt.Println("写入错误:", err)
        }
    }
}
```

### 6.3 逐行读取CSV
```go
func readCSVLineByLine(filename string) error {
    file, err := os.Open(filename)
    if err != nil {
        return err
    }
    defer file.Close()

    reader := csv.NewReader(file)
    for {
        record, err := reader.Read()
        if err == io.EOF {
            break
        }
        if err != nil {
            return err
        }
        fmt.Println(record)
    }
    return nil
}
```

## 7. 代码示例

### 7.1 日志文件处理
```go
package main

import (
    "bufio"
    "fmt"
    "os"
    "strings"
    "time"
)

type LogEntry struct {
    Time    time.Time
    Level   string
    Message string
}

func parseLogFile(filename string) ([]LogEntry, error) {
    file, err := os.Open(filename)
    if err != nil {
        return nil, err
    }
    defer file.Close()

    var entries []LogEntry
    scanner := bufio.NewScanner(file)

    for scanner.Scan() {
        line := scanner.Text()
        parts := strings.SplitN(line, " ", 3)
        if len(parts) < 3 {
            continue
        }

        t, err := time.Parse("2006-01-02T15:04:05", parts[0])
        if err != nil {
            continue
        }

        entries = append(entries, LogEntry{
            Time:    t,
            Level:   parts[1],
            Message: parts[2],
        })
    }

    return entries, scanner.Err()
}
```

### 7.2 配置文件管理
```go
package main

import (
    "encoding/json"
    "os"
)

type Config struct {
    Server struct {
        Host string `json:"host"`
        Port int    `json:"port"`
    } `json:"server"`
    Database struct {
        Driver string `json:"driver"`
        DSN    string `json:"dsn"`
    } `json:"database"`
}

func LoadConfig(filename string) (*Config, error) {
    data, err := os.ReadFile(filename)
    if err != nil {
        return nil, err
    }

    config := &Config{}
    err = json.Unmarshal(data, config)
    if err != nil {
        return nil, err
    }

    return config, nil
}

func SaveConfig(filename string, config *Config) error {
    data, err := json.MarshalIndent(config, "", "  ")
    if err != nil {
        return err
    }
    return os.WriteFile(filename, data, 0644)
}
```

## 课后练习

### 练习1：文件统计
编写一个程序，统计文本文件中的行数、单词数和字符数。

### 练习2：CSV处理
编写一个程序，读取CSV文件并计算某列的平均值。

### 练习3：JSON转换
编写一个程序，将CSV文件转换为JSON格式。

### 练习4：日志分析
编写一个日志分析程序，解析日志文件并生成统计报告。

## 参考资源
- [os包文档](https://pkg.go.dev/os)
- [bufio包文档](https://pkg.go.dev/bufio)
- [encoding/json文档](https://pkg.go.dev/encoding/json)
- [encoding/csv文档](https://pkg.go.dev/encoding/csv)

## 下一课预告
下一课我们将学习网络编程，包括HTTP客户端、HTTP服务器和RESTful API。
