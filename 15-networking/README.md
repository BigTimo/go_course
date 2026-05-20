# 第十三课：网络编程

## 前置知识
- 第14章：文件操作

## 学习目标
- 掌握HTTP客户端的使用
- 学会创建HTTP服务器
- 理解RESTful API设计
- 掌握中间件的使用

## 1. HTTP客户端

### 1.1 基本GET请求
```go
import (
    "fmt"
    "io"
    "net/http"
)

func main() {
    resp, err := http.Get("https://httpbin.org/get")
    if err != nil {
        fmt.Println("错误:", err)
        return
    }
    defer resp.Body.Close()

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        fmt.Println("读取错误:", err)
        return
    }

    fmt.Println("状态码:", resp.StatusCode)
    fmt.Println("响应体:", string(body))
}
```

### 1.2 POST请求
```go
import (
    "bytes"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
)

func main() {
    data := map[string]string{
        "name":  "张三",
        "email": "test@example.com",
    }
    jsonData, _ := json.Marshal(data)

    resp, err := http.Post(
        "https://httpbin.org/post",
        "application/json",
        bytes.NewBuffer(jsonData),
    )
    if err != nil {
        fmt.Println("错误:", err)
        return
    }
    defer resp.Body.Close()

    body, _ := io.ReadAll(resp.Body)
    fmt.Println(string(body))
}
```

### 1.3 自定义请求
```go
func main() {
    client := &http.Client{Timeout: 10 * time.Second}

    req, err := http.NewRequest("GET", "https://httpbin.org/get", nil)
    if err != nil {
        fmt.Println("错误:", err)
        return
    }

    req.Header.Set("Authorization", "Bearer token123")
    req.Header.Set("Content-Type", "application/json")

    resp, err := client.Do(req)
    if err != nil {
        fmt.Println("请求错误:", err)
        return
    }
    defer resp.Body.Close()

    body, _ := io.ReadAll(resp.Body)
    fmt.Println(string(body))
}
```

### 1.4 处理响应
```go
func fetchData(url string) ([]byte, error) {
    resp, err := http.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("HTTP错误: %d", resp.StatusCode)
    }

    return io.ReadAll(resp.Body)
}
```

## 2. HTTP服务器

### 2.1 基本服务器
```go
import (
    "fmt"
    "net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hello, %s!", r.URL.Path[1:])
}

func main() {
    http.HandleFunc("/", handler)
    fmt.Println("服务器启动在 :8080")
    http.ListenAndServe(":8080", nil)
}
```

### 2.2 多个路由
```go
func main() {
    http.HandleFunc("/", homeHandler)
    http.HandleFunc("/about", aboutHandler)
    http.HandleFunc("/api/users", usersHandler)

    fmt.Println("服务器启动在 :8080")
    http.ListenAndServe(":8080", nil)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "首页")
}

func aboutHandler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "关于我们")
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        fmt.Fprintf(w, "获取用户列表")
    case http.MethodPost:
        fmt.Fprintf(w, "创建用户")
    default:
        http.Error(w, "方法不允许", http.StatusMethodNotAllowed)
    }
}
```

### 2.3 使用ServeMux
```go
func main() {
    mux := http.NewServeMux()

    mux.HandleFunc("/", homeHandler)
    mux.HandleFunc("/api/", apiHandler)

    server := &http.Server{
        Addr:         ":8080",
        Handler:      mux,
        ReadTimeout:  10 * time.Second,
        WriteTimeout: 10 * time.Second,
    }

    fmt.Println("服务器启动在 :8080")
    server.ListenAndServe()
}
```

### 2.4 处理JSON
```go
type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    switch r.Method {
    case http.MethodGet:
        users := []User{
            {ID: 1, Name: "张三", Email: "zhangsan@example.com"},
            {ID: 2, Name: "李四", Email: "lisi@example.com"},
        }
        json.NewEncoder(w).Encode(users)

    case http.MethodPost:
        var user User
        if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(user)
    }
}
```

## 3. RESTful API

### 3.1 RESTful设计原则
- GET：获取资源
- POST：创建资源
- PUT：更新资源（完整更新）
- PATCH：部分更新
- DELETE：删除资源

### 3.2 RESTful API示例
```go
package main

import (
    "encoding/json"
    "fmt"
    "net/http"
    "strconv"
    "strings"
)

type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

var users = []User{
    {ID: 1, Name: "张三", Email: "zhangsan@example.com"},
    {ID: 2, Name: "李四", Email: "lisi@example.com"},
}

func usersHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    switch r.Method {
    case http.MethodGet:
        json.NewEncoder(w).Encode(users)

    case http.MethodPost:
        var user User
        if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        user.ID = len(users) + 1
        users = append(users, user)
        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(user)
    }
}

func userHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "application/json")

    idStr := strings.TrimPrefix(r.URL.Path, "/api/users/")
    id, err := strconv.Atoi(idStr)
    if err != nil {
        http.Error(w, "无效的ID", http.StatusBadRequest)
        return
    }

    switch r.Method {
    case http.MethodGet:
        for _, user := range users {
            if user.ID == id {
                json.NewEncoder(w).Encode(user)
                return
            }
        }
        http.Error(w, "用户不存在", http.StatusNotFound)

    case http.MethodPut:
        var updatedUser User
        if err := json.NewDecoder(r.Body).Decode(&updatedUser); err != nil {
            http.Error(w, err.Error(), http.StatusBadRequest)
            return
        }
        for i, user := range users {
            if user.ID == id {
                updatedUser.ID = id
                users[i] = updatedUser
                json.NewEncoder(w).Encode(updatedUser)
                return
            }
        }
        http.Error(w, "用户不存在", http.StatusNotFound)

    case http.MethodDelete:
        for i, user := range users {
            if user.ID == id {
                users = append(users[:i], users[i+1:]...)
                w.WriteHeader(http.StatusNoContent)
                return
            }
        }
        http.Error(w, "用户不存在", http.StatusNotFound)
    }
}

func main() {
    http.HandleFunc("/api/users", usersHandler)
    http.HandleFunc("/api/users/", userHandler)

    fmt.Println("API服务器启动在 :8080")
    http.ListenAndServe(":8080", nil)
}
```

## 4. 中间件

### 4.1 什么是中间件
中间件是在请求到达处理函数之前或响应发送之后执行的代码。常用于日志记录、认证、CORS等。

### 4.2 日志中间件
```go
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        next(w, r)
        fmt.Printf("[%s] %s %s %v\n", r.Method, r.URL.Path, r.RemoteAddr, time.Since(start))
    }
}

func main() {
    http.HandleFunc("/", loggingMiddleware(homeHandler))
    http.ListenAndServe(":8080", nil)
}
```

### 4.3 认证中间件
```go
func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        token := r.Header.Get("Authorization")
        if token == "" {
            http.Error(w, "未授权", http.StatusUnauthorized)
            return
        }
        // 验证token...
        next(w, r)
    }
}
```

### 4.4 CORS中间件
```go
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        w.Header().Set("Access-Control-Allow-Origin", "*")
        w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

        if r.Method == "OPTIONS" {
            w.WriteHeader(http.StatusOK)
            return
        }

        next(w, r)
    }
}
```

### 4.5 中间件链
```go
func chain(handler http.HandlerFunc, middlewares ...func(http.HandlerFunc) http.HandlerFunc) http.HandlerFunc {
    for i := len(middlewares) - 1; i >= 0; i-- {
        handler = middlewares[i](handler)
    }
    return handler
}

func main() {
    handler := chain(
        homeHandler,
        loggingMiddleware,
        corsMiddleware,
        authMiddleware,
    )

    http.HandleFunc("/", handler)
    http.ListenAndServe(":8080", nil)
}
```

## 5. Go 1.22+ 路由增强

### 5.1 方法路由
Go 1.22+ 的标准库ServeMux支持基于HTTP方法的路由。

```go
package main

import (
    "fmt"
    "net/http"
)

func main() {
    mux := http.NewServeMux()

    // Go 1.22+ 支持方法路由语法
    mux.HandleFunc("GET /api/users", getUsers)
    mux.HandleFunc("POST /api/users", createUser)
    mux.HandleFunc("GET /api/users/{id}", getUser)
    mux.HandleFunc("PUT /api/users/{id}", updateUser)
    mux.HandleFunc("DELETE /api/users/{id}", deleteUser)

    http.ListenAndServe(":8080", mux)
}

func getUsers(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "获取所有用户")
}

func createUser(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintln(w, "创建用户")
}

func getUser(w http.ResponseWriter, r *http.Request) {
    // Go 1.22+ 支持路径参数
    id := r.PathValue("id")
    fmt.Fprintf(w, "获取用户: %s", id)
}

func updateUser(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")
    fmt.Fprintf(w, "更新用户: %s", id)
}

func deleteUser(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")
    fmt.Fprintf(w, "删除用户: %s", id)
}
```

### 5.2 路径参数
Go 1.22+ 支持在路径中使用`{name}`捕获参数。

```go
mux.HandleFunc("GET /api/users/{id}", getUser)
mux.HandleFunc("GET /api/users/{id}/posts/{postId}", getUserPost)

func getUser(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")
    fmt.Fprintf(w, "用户ID: %s", id)
}

func getUserPost(w http.ResponseWriter, r *http.Request) {
    id := r.PathValue("id")
    postId := r.PathValue("postId")
    fmt.Fprintf(w, "用户 %s 的帖子 %s", id, postId)
}
```

### 5.3 通配符路由
```go
// 匹配所有以/static/开头的路径
mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))
```

### 5.4 关于Gorilla Mux
[Gorilla Mux](https://github.com/gorilla/mux) 曾是最流行的Go路由库，但已于2022年归档。Go 1.22+ 标准库已支持方法路由和路径参数，建议使用标准库。

如果需要更高级的功能（如正则匹配、中间件链），可以考虑使用 [chi](https://github.com/go-chi/chi) 等活跃维护的第三方库。

## 6. 代码示例

### 6.1 简单的Web服务器
```go
package main

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "time"
)

type Response struct {
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
    Time    string      `json:"time"`
}

func jsonResponse(w http.ResponseWriter, data interface{}, status int) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
    jsonResponse(w, Response{
        Message: "欢迎访问API",
        Time:    time.Now().Format(time.RFC3339),
    }, http.StatusOK)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
    jsonResponse(w, Response{
        Message: "服务正常",
        Data: map[string]string{
            "status": "ok",
            "uptime": time.Since(startTime).String(),
        },
        Time: time.Now().Format(time.RFC3339),
    }, http.StatusOK)
}

var startTime = time.Now()

func main() {
    http.HandleFunc("/", homeHandler)
    http.HandleFunc("/health", healthHandler)

    server := &http.Server{
        Addr:         ":8080",
        ReadTimeout:  10 * time.Second,
        WriteTimeout: 10 * time.Second,
    }

    fmt.Println("服务器启动在 http://localhost:8080")
    log.Fatal(server.ListenAndServe())
}
```

## 课后练习

### 练习1：HTTP客户端
编写一个HTTP客户端，能够发送GET和POST请求，并处理JSON响应。

### 练习2：静态文件服务器
创建一个静态文件服务器，能够提供HTML、CSS和JS文件。

### 练习3：RESTful API
实现一个完整的TODO API，支持CRUD操作。

### 练习4：中间件
实现一个限流中间件，限制每个IP每分钟最多100次请求。

## 参考资源
- [net/http文档](https://pkg.go.dev/net/http)
- [Go Web编程](https://go.dev/doc/articles/wiki)
- [Go 1.22 Release Notes](https://go.dev/doc/go1.22#enhanced_routing_patterns)
- [chi路由库](https://github.com/go-chi/chi)（第三方替代方案）

## 下一课预告
下一课我们将学习数据库操作，包括database/sql包、MySQL/PostgreSQL连接和CRUD操作。
