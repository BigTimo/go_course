# 第九课：并发编程

## 前置知识
- 第12章：错误处理

## 学习目标
- 掌握Goroutine的使用
- 理解Channel的概念和操作
- 学会使用Select语句
- 掌握sync包的使用
- 学会使用Context包进行并发控制
- 了解常见并发模式

## 1. Goroutine

### 1.1 什么是Goroutine
Goroutine是Go语言中的轻量级线程，由Go运行时管理。创建成本极低，一个程序可以轻松创建成千上万个Goroutine。

### 1.2 启动Goroutine
```go
package main

import (
    "fmt"
    "time"
)

func sayHello(name string) {
    for i := 0; i < 5; i++ {
        fmt.Printf("%s: Hello %d\n", name, i)
        time.Sleep(100 * time.Millisecond)
    }
}

func main() {
    go sayHello("Goroutine1") // 启动goroutine
    go sayHello("Goroutine2") // 启动goroutine
    sayHello("Main")          // 主goroutine
}
```

### 1.3 匿名Goroutine
```go
func main() {
    go func() {
        fmt.Println("匿名goroutine")
    }()
    time.Sleep(time.Second)
}
```

### 1.4 WaitGroup
```go
import "sync"

func main() {
    var wg sync.WaitGroup

    for i := 0; i < 5; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            fmt.Printf("Worker %d 完成\n", id)
        }(i)
    }

    wg.Wait() // 等待所有goroutine完成
    fmt.Println("所有worker已完成")
}
```

## 2. Channel

### 2.1 创建Channel
```go
ch := make(chan int)        // 无缓冲channel
ch2 := make(chan int, 10)   // 带缓冲channel，容量10
```

### 2.2 发送和接收
```go
ch := make(chan int)

// 发送数据
ch <- 42

// 接收数据
value := <-ch

// 接收并检查是否关闭
value, ok := <-ch
```

### 2.3 基本使用
```go
package main

import "fmt"

func main() {
    ch := make(chan string)

    go func() {
        ch <- "Hello from goroutine"
    }()

    msg := <-ch
    fmt.Println(msg)
}
```

### 2.4 缓冲Channel
```go
ch := make(chan int, 3)

ch <- 1
ch <- 2
ch <- 3
// ch <- 4  // 会阻塞，因为缓冲区已满

fmt.Println(<-ch) // 1
fmt.Println(<-ch) // 2
fmt.Println(<-ch) // 3
```

### 2.5 关闭Channel
```go
func producer(ch chan<- int) {
    for i := 0; i < 5; i++ {
        ch <- i
    }
    close(ch) // 关闭channel
}

func main() {
    ch := make(chan int)
    go producer(ch)

    // 使用range遍历channel
    for value := range ch {
        fmt.Println(value)
    }
}
```

### 2.6 单向Channel
```go
// 只能发送
func producer(ch chan<- int) {
    ch <- 42
}

// 只能接收
func consumer(ch <-chan int) {
    value := <-ch
    fmt.Println(value)
}
```

## 3. Select语句

### 3.1 基本select
```go
func main() {
    ch1 := make(chan string)
    ch2 := make(chan string)

    go func() {
        time.Sleep(100 * time.Millisecond)
        ch1 <- "from ch1"
    }()

    go func() {
        time.Sleep(200 * time.Millisecond)
        ch2 <- "from ch2"
    }()

    select {
    case msg := <-ch1:
        fmt.Println("收到:", msg)
    case msg := <-ch2:
        fmt.Println("收到:", msg)
    }
}
```

### 3.2 超时控制
```go
func main() {
    ch := make(chan string)

    go func() {
        time.Sleep(2 * time.Second)
        ch <- "result"
    }()

    select {
    case result := <-ch:
        fmt.Println("结果:", result)
    case <-time.After(1 * time.Second):
        fmt.Println("超时")
    }
}
```

### 3.3 非阻塞操作
```go
func main() {
    ch := make(chan int, 1)

    select {
    case ch <- 42:
        fmt.Println("发送成功")
    default:
        fmt.Println("channel已满")
    }

    select {
    case value := <-ch:
        fmt.Println("接收到:", value)
    default:
        fmt.Println("channel为空")
    }
}
```

### 3.4 永久等待
```go
func main() {
    ch1 := make(chan string)
    ch2 := make(chan string)

    go func() {
        for {
            time.Sleep(100 * time.Millisecond)
            ch1 <- "tick"
        }
    }()

    go func() {
        for {
            time.Sleep(200 * time.Millisecond)
            ch2 <- "tock"
        }
    }()

    for {
        select {
        case msg := <-ch1:
            fmt.Println(msg)
        case msg := <-ch2:
            fmt.Println(msg)
        }
    }
}
```

## 4. sync包

### 4.1 Mutex互斥锁
```go
import (
    "sync"
    "fmt"
)

type SafeCounter struct {
    mu    sync.Mutex
    value int
}

func (c *SafeCounter) Increment() {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.value++
}

func (c *SafeCounter) Value() int {
    c.mu.Lock()
    defer c.mu.Unlock()
    return c.value
}

func main() {
    counter := &SafeCounter{}
    var wg sync.WaitGroup

    for i := 0; i < 1000; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            counter.Increment()
        }()
    }

    wg.Wait()
    fmt.Println("计数器值:", counter.Value()) // 1000
}
```

### 4.2 RWMutex读写锁
```go
type SafeMap struct {
    mu    sync.RWMutex
    items map[string]int
}

func (m *SafeMap) Get(key string) (int, bool) {
    m.mu.RLock()
    defer m.mu.RUnlock()
    val, ok := m.items[key]
    return val, ok
}

func (m *SafeMap) Set(key string, value int) {
    m.mu.Lock()
    defer m.mu.Unlock()
    m.items[key] = value
}
```

### 4.3 Once
```go
var once sync.Once
var instance *Singleton

func GetInstance() *Singleton {
    once.Do(func() {
        instance = &Singleton{}
    })
    return instance
}
```

## 5. Context包

### 5.1 什么是Context
Context（上下文）是Go 1.7引入的标准库包，用于在goroutine之间传递截止时间、取消信号和请求范围的值。

**使用场景**：
- 设置操作的超时时间
- 取消长时间运行的操作
- 传递请求范围的数据（如请求ID）

### 5.2 context.Background和context.TODO
```go
package main

import (
    "context"
    "fmt"
)

func main() {
    // Background通常用于主函数、初始化和测试
    ctx := context.Background()
    fmt.Println(ctx)  // context.Background

    // TODO用于不确定使用什么Context的场合
    ctx = context.TODO()
    fmt.Println(ctx)  // context.TODO
}
```

### 5.3 context.WithCancel
```go
package main

import (
    "context"
    "fmt"
    "time"
)

func worker(ctx context.Context, name string) {
    for {
        select {
        case <-ctx.Done():
            fmt.Printf("%s: 收到取消信号，退出\n", name)
            return
        default:
            fmt.Printf("%s: 工作中...\n", name)
            time.Sleep(500 * time.Millisecond)
        }
    }
}

func main() {
    ctx, cancel := context.WithCancel(context.Background())

    go worker(ctx, "worker-1")
    go worker(ctx, "worker-2")

    time.Sleep(2 * time.Second)
    fmt.Println("主程序：发送取消信号")
    cancel()  // 取消所有goroutine

    time.Sleep(1 * time.Second)  // 等待goroutine退出
}
```

### 5.4 context.WithTimeout
```go
package main

import (
    "context"
    "fmt"
    "time"
)

func longRunningTask(ctx context.Context) (string, error) {
    select {
    case <-time.After(3 * time.Second):
        return "任务完成", nil
    case <-ctx.Done():
        return "", ctx.Err()  // 返回取消原因
    }
}

func main() {
    // 设置2秒超时
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
    defer cancel()  // 确保取消函数被调用

    result, err := longRunningTask(ctx)
    if err != nil {
        fmt.Println("错误:", err)  // 错误: context deadline exceeded
    } else {
        fmt.Println("结果:", result)
    }
}
```

### 5.5 context.WithDeadline
```go
package main

import (
    "context"
    "fmt"
    "time"
)

func main() {
    // 设置具体的截止时间
    deadline := time.Now().Add(2 * time.Second)
    ctx, cancel := context.WithDeadline(context.Background(), deadline)
    defer cancel()

    select {
    case <-time.After(3 * time.Second):
        fmt.Println("任务完成")
    case <-ctx.Done():
        fmt.Println("超时:", ctx.Err())  // 超时: context deadline exceeded
    }
}
```

### 5.6 context.WithValue
```go
package main

import (
    "context"
    "fmt"
)

type contextKey string

const (
    userIDKey   contextKey = "userID"
    requestIDKey contextKey = "requestID"
)

func processRequest(ctx context.Context) {
    userID := ctx.Value(userIDKey).(string)
    requestID := ctx.Value(requestIDKey).(string)
    fmt.Printf("处理请求: userID=%s, requestID=%s\n", userID, requestID)
}

func main() {
    ctx := context.Background()
    ctx = context.WithValue(ctx, userIDKey, "user-123")
    ctx = context.WithValue(ctx, requestIDKey, "req-456")

    processRequest(ctx)
}
```

### 5.7 Context最佳实践
```go
// 1. Context作为函数的第一个参数
func DoSomething(ctx context.Context, arg Arg) error {
    // ...
}

// 2. 不要将Context存储在结构体中
// ❌ 错误做法
type Service struct {
    ctx context.Context  // 不推荐
}

// ✅ 正确做法
type Service struct {
    // 其他字段
}

func (s *Service) DoWork(ctx context.Context) error {
    // 使用传入的ctx
}

// 3. 使用context.TODO()作为占位符
func NotReady() {
    ctx := context.TODO()  // 表示后续会替换为合适的Context
    _ = ctx
}

// 4. 及时调用cancel函数
func example() {
    ctx, cancel := context.WithTimeout(context.Background(), time.Second)
    defer cancel()  // 确保资源释放
    // 使用ctx...
}
```

## 6. 并发模式

### 6.1 Fan-out Fan-in
```go
func fanOut(input <-chan int, workers int) []<-chan int {
    channels := make([]<-chan int, workers)
    for i := 0; i < workers; i++ {
        channels[i] = worker(input)
    }
    return channels
}

func fanIn(channels ...<-chan int) <-chan int {
    var wg sync.WaitGroup
    merged := make(chan int)

    for _, ch := range channels {
        wg.Add(1)
        go func(c <-chan int) {
            defer wg.Done()
            for value := range c {
                merged <- value
            }
        }(ch)
    }

    go func() {
        wg.Wait()
        close(merged)
    }()

    return merged
}
```

### 6.2 Pipeline
```go
func generate(nums ...int) <-chan int {
    out := make(chan int)
    go func() {
        for _, n := range nums {
            out <- n
        }
        close(out)
    }()
    return out
}

func square(in <-chan int) <-chan int {
    out := make(chan int)
    go func() {
        for n := range in {
            out <- n * n
        }
        close(out)
    }()
    return out
}

func main() {
    c := generate(1, 2, 3, 4, 5)
    out := square(c)

    for result := range out {
        fmt.Println(result)
    }
}
```

### 6.3 Worker Pool
```go
func workerPool(jobs <-chan int, results chan<- int, workers int) {
    var wg sync.WaitGroup

    for i := 0; i < workers; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            for job := range jobs {
                results <- job * 2 // 处理任务
            }
        }(i)
    }

    go func() {
        wg.Wait()
        close(results)
    }()
}

func main() {
    jobs := make(chan int, 100)
    results := make(chan int, 100)

    go workerPool(jobs, results, 3)

    for i := 0; i < 10; i++ {
        jobs <- i
    }
    close(jobs)

    for result := range results {
        fmt.Println(result)
    }
}
```

## 7. 代码示例

### 7.1 并发下载器
```go
package main

import (
    "fmt"
    "sync"
    "time"
)

func download(url string, wg *sync.WaitGroup, results chan<- string) {
    defer wg.Done()
    time.Sleep(time.Second) // 模拟下载
    results <- fmt.Sprintf("完成下载: %s", url)
}

func main() {
    urls := []string{
        "http://example.com/file1",
        "http://example.com/file2",
        "http://example.com/file3",
    }

    var wg sync.WaitGroup
    results := make(chan string, len(urls))

    for _, url := range urls {
        wg.Add(1)
        go download(url, &wg, results)
    }

    go func() {
        wg.Wait()
        close(results)
    }()

    for result := range results {
        fmt.Println(result)
    }
}
```

## 课后练习

### 练习1：生产者消费者
实现一个生产者-消费者模型，使用channel进行通信。

### 练习2：并发计数器
使用Mutex实现一个线程安全的计数器，启动100个goroutine并发递增。

### 练习3：超时控制
编写一个函数，模拟远程调用，使用select实现超时控制。

### 练习4：扇出扇入
实现一个扇出扇入模式，将任务分发给多个worker处理，然后汇总结果。

## 参考资源
- [Go语言并发](https://golang.org/doc/effective_go#concurrency)
- [Go语言Channel](https://golang.org/doc/effective_go#channels)
- [sync包文档](https://pkg.go.dev/sync)
- [Go并发模式](https://go.dev/blog/pipelines)

## 下一课预告
下一课我们将学习文件操作，包括文件读写、目录操作和JSON处理。
