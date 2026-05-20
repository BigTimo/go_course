# 第十五课：综合项目

## 前置知识
- 第16章：数据库操作

## 学习目标
- 综合运用所学知识
- 掌握命令行工具开发
- 学会构建Web应用
- 了解微服务基础

## 1. 命令行工具

### 1.1 使用os.Args
```go
package main

import (
    "fmt"
    "os"
    "strconv"
)

func main() {
    args := os.Args

    if len(args) < 4 {
        fmt.Println("用法: calc <num1> <operator> <num2>")
        os.Exit(1)
    }

    num1, err := strconv.ParseFloat(args[1], 64)
    if err != nil {
        fmt.Println("无效的数字:", args[1])
        os.Exit(1)
    }

    operator := args[2]

    num2, err := strconv.ParseFloat(args[3], 64)
    if err != nil {
        fmt.Println("无效的数字:", args[3])
        os.Exit(1)
    }

    var result float64
    switch operator {
    case "+":
        result = num1 + num2
    case "-":
        result = num1 - num2
    case "*":
        result = num1 * num2
    case "/":
        if num2 == 0 {
            fmt.Println("错误: 除数不能为0")
            os.Exit(1)
        }
        result = num1 / num2
    default:
        fmt.Println("无效的运算符:", operator)
        os.Exit(1)
    }

    fmt.Printf("%.2f %s %.2f = %.2f\n", num1, operator, num2, result)
}
```

### 1.2 使用flag包
```go
package main

import (
    "flag"
    "fmt"
)

func main() {
    name := flag.String("name", "World", "要问候的名字")
    count := flag.Int("count", 1, "问候次数")
    uppercase := flag.Bool("uppercase", false, "是否大写输出")

    flag.Parse()

    greeting := fmt.Sprintf("Hello, %s!", *name)
    if *uppercase {
        greeting = strings.ToUpper(greeting)
    }

    for i := 0; i < *count; i++ {
        fmt.Println(greeting)
    }
}

// 使用:
// hello -name=Go -count=3 -uppercase
```

### 1.3 使用cobra库
```bash
go get github.com/spf13/cobra
```

```go
package main

import (
    "fmt"
    "os"

    "github.com/spf13/cobra"
)

func main() {
    var rootCmd = &cobra.Command{
        Use:   "myapp",
        Short: "我的应用程序",
        Long:  "这是一个示例命令行应用程序",
    }

    var helloCmd = &cobra.Command{
        Use:   "hello [name]",
        Short: "打招呼",
        Args:  cobra.ExactArgs(1),
        Run: func(cmd *cobra.Command, args []string) {
            fmt.Printf("Hello, %s!\n", args[0])
        },
    }

    rootCmd.AddCommand(helloCmd)

    if err := rootCmd.Execute(); err != nil {
        fmt.Println(err)
        os.Exit(1)
    }
}
```

## 2. Web应用

### 2.1 任务管理系统
```go
package main

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "strconv"
    "sync"
    "time"
)

// Task 任务结构体
type Task struct {
    ID          int       `json:"id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
    Status      string    `json:"status"` // pending, in_progress, completed
    Priority    string    `json:"priority"` // low, medium, high
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

// TaskStore 任务存储
type TaskStore struct {
    mu       sync.RWMutex
    tasks    []Task
    nextID   int
}

// NewTaskStore 创建新的任务存储
func NewTaskStore() *TaskStore {
    return &TaskStore{
        tasks:  []Task{},
        nextID: 1,
    }
}

// Add 添加任务
func (s *TaskStore) Add(title, description, priority string) Task {
    s.mu.Lock()
    defer s.mu.Unlock()

    now := time.Now()
    task := Task{
        ID:          s.nextID,
        Title:       title,
        Description: description,
        Status:      "pending",
        Priority:    priority,
        CreatedAt:   now,
        UpdatedAt:   now,
    }
    s.tasks = append(s.tasks, task)
    s.nextID++
    return task
}

// GetAll 获取所有任务
func (s *TaskStore) GetAll() []Task {
    s.mu.RLock()
    defer s.mu.RUnlock()
    return s.tasks
}

// GetByID 根据ID获取任务
func (s *TaskStore) GetByID(id int) (Task, bool) {
    s.mu.RLock()
    defer s.mu.RUnlock()

    for _, task := range s.tasks {
        if task.ID == id {
            return task, true
        }
    }
    return Task{}, false
}

// Update 更新任务
func (s *TaskStore) Update(id int, title, description, status, priority string) bool {
    s.mu.Lock()
    defer s.mu.Unlock()

    for i, task := range s.tasks {
        if task.ID == id {
            if title != "" {
                s.tasks[i].Title = title
            }
            if description != "" {
                s.tasks[i].Description = description
            }
            if status != "" {
                s.tasks[i].Status = status
            }
            if priority != "" {
                s.tasks[i].Priority = priority
            }
            s.tasks[i].UpdatedAt = time.Now()
            return true
        }
    }
    return false
}

// Delete 删除任务
func (s *TaskStore) Delete(id int) bool {
    s.mu.Lock()
    defer s.mu.Unlock()

    for i, task := range s.tasks {
        if task.ID == id {
            s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
            return true
        }
    }
    return false
}

var store = NewTaskStore()

// apiTasksHandler 处理 /api/tasks 请求
func apiTasksHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    switch r.Method {
    case http.MethodGet:
        json.NewEncoder(w).Encode(store.GetAll())

    case http.MethodPost:
        var input struct {
            Title       string `json:"title"`
            Description string `json:"description"`
            Priority    string `json:"priority"`
        }
        if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        task := store.Add(input.Title, input.Description, input.Priority)
        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(task)

    default:
        http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
    }
}

// apiTaskHandler 处理 /api/task 请求
func apiTaskHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    idStr := r.URL.Query().Get("id")
    id, err := strconv.Atoi(idStr)
    if err != nil {
        http.Error(w, "无效的ID", http.StatusBadRequest)
        return
    }

    switch r.Method {
    case http.MethodGet:
        task, found := store.GetByID(id)
        if found {
            json.NewEncoder(w).Encode(task)
        } else {
            http.Error(w, "未找到", http.StatusNotFound)
        }

    case http.MethodPut:
        var input struct {
            Title       string `json:"title"`
            Description string `json:"description"`
            Status      string `json:"status"`
            Priority    string `json:"priority"`
        }
        if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        if store.Update(id, input.Title, input.Description, input.Status, input.Priority) {
            json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
        } else {
            http.Error(w, "未找到", http.StatusNotFound)
        }

    case http.MethodDelete:
        if store.Delete(id) {
            json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
        } else {
            http.Error(w, "未找到", http.StatusNotFound)
        }

    default:
        http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
    }
}

func main() {
    http.HandleFunc("/api/tasks", apiTasksHandler)
    http.HandleFunc("/api/task", apiTaskHandler)

    fmt.Println("任务管理系统启动在 http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
```

### 2.2 HTML模板渲染
```go
package main

import (
    "html/template"
    "net/http"
)

type PageData struct {
    Title string
    Items []string
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
    tmpl := template.Must(template.ParseFiles("templates/index.html"))

    data := PageData{
        Title: "我的网站",
        Items: []string{"项目1", "项目2", "项目3"},
    }

    tmpl.Execute(w, data)
}

func main() {
    http.HandleFunc("/", homeHandler)
    http.ListenAndServe(":8080", nil)
}
```

```html
<!-- templates/index.html -->
<!DOCTYPE html>
<html>
<head>
    <title>{{.Title}}</title>
</head>
<body>
    <h1>{{.Title}}</h1>
    <ul>
        {{range .Items}}
        <li>{{.}}</li>
        {{end}}
    </ul>
</body>
</html>
```

## 3. 微服务基础

### 3.1 gRPC服务
```bash
go get google.golang.org/grpc
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

### 3.2 Proto文件
```protobuf
// user.proto
syntax = "proto3";

package user;

option go_package = "./proto";

service UserService {
    rpc GetUser(GetUserRequest) returns (User);
    rpc ListUsers(ListUsersRequest) returns (ListUsersResponse);
}

message GetUserRequest {
    int32 id = 1;
}

message User {
    int32 id = 1;
    string name = 2;
    string email = 3;
}

message ListUsersRequest {
    int32 page = 1;
    int32 page_size = 2;
}

message ListUsersResponse {
    repeated User users = 1;
    int32 total = 2;
}
```

### 3.3 gRPC服务实现
```go
package main

import (
    "context"
    "fmt"
    "log"
    "net"

    "google.golang.org/grpc"
    pb "myproject/proto"
)

type server struct {
    pb.UnimplementedUserServiceServer
    users map[int32]*pb.User
}

func (s *server) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
    user, ok := s.users[req.Id]
    if !ok {
        return nil, fmt.Errorf("用户 %d 不存在", req.Id)
    }
    return user, nil
}

func (s *server) ListUsers(ctx context.Context, req *pb.ListUsersRequest) (*pb.ListUsersResponse, error) {
    var users []*pb.User
    for _, user := range s.users {
        users = append(users, user)
    }

    return &pb.ListUsersResponse{
        Users: users,
        Total: int32(len(users)),
    }, nil
}

func main() {
    lis, err := net.Listen("tcp", ":50051")
    if err != nil {
        log.Fatal(err)
    }

    s := grpc.NewServer()
    pb.RegisterUserServiceServer(s, &server{
        users: map[int32]*pb.User{
            1: {Id: 1, Name: "张三", Email: "zhangsan@example.com"},
            2: {Id: 2, Name: "李四", Email: "lisi@example.com"},
        },
    })

    fmt.Println("gRPC服务器启动在 :50051")
    if err := s.Serve(lis); err != nil {
        log.Fatal(err)
    }
}
```

## 4. 项目结构最佳实践

### 4.1 推荐的项目结构
```
myproject/
├── cmd/
│   ├── server/
│   │   └── main.go
│   └── cli/
│       └── main.go
├── internal/
│   ├── handler/
│   ├── service/
│   ├── repository/
│   └── model/
├── pkg/
│   ├── config/
│   ├── logger/
│   └── utils/
├── api/
│   └── proto/
├── configs/
│   └── config.yaml
├── scripts/
│   └── build.sh
├── docs/
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

### 4.2 Makefile示例
```makefile
.PHONY: build run test clean

build:
	go build -o bin/server cmd/server/main.go

run: build
	./bin/server

test:
	go test ./...

clean:
	rm -rf bin/

lint:
	golangci-lint run

deps:
	go mod tidy

proto:
	protoc --go_out=. --go-grpc_out=. api/proto/*.proto
```

## 5. 综合练习

### 5.1 任务管理API
构建一个完整的任务管理RESTful API，包括：
- 用户认证（JWT）
- 任务CRUD操作
- 任务分类和标签
- 分页和过滤
- 错误处理
- 日志记录

### 5.2 命令行工具
开发一个文件管理工具，支持：
- 列出目录内容
- 搜索文件
- 复制/移动文件
- 文件统计
- 批量重命名

### 5.3 微服务示例
实现一个简单的电商微服务：
- 用户服务
- 商品服务
- 订单服务
- API网关

## 参考资源
- [Go项目布局](https://github.com/golang-standards/project-layout)
- [Cobra文档](https://github.com/spf13/cobra)
- [gRPC Go](https://grpc.io/docs/languages/go/)
- [Go Web框架](https://github.com/gin-gonic/gin)

## 课程总结

恭喜你完成了Go语言学习课程！让我们回顾一下学过的内容：

1. **基础语法**：变量、数据类型、运算符
2. **流程控制**：if、for、switch
3. **函数**：多返回值、闭包、defer
4. **数据结构**：数组、切片、映射
5. **面向对象**：结构体、接口
6. **并发编程**：Goroutine、Channel
7. **错误处理**：error接口、panic/recover
8. **包管理**：Go Modules
9. **文件操作**：读写、JSON、CSV
10. **网络编程**：HTTP、RESTful API
11. **数据库**：SQL操作、事务
12. **项目实战**：命令行工具、Web应用、微服务

## 继续学习

- 阅读Go官方文档和博客
- 参与开源项目
- 构建自己的项目
- 学习更多框架和工具

祝你在Go语言的世界里编程愉快！
