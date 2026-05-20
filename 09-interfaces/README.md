# 第八课：接口

## 前置知识
- 第08章：结构体

## 学习目标
- 掌握接口的定义和实现
- 理解隐式实现的概念
- 学会使用空接口
- 掌握类型断言和类型switch
- 理解接口组合

## 1. 接口定义

### 1.1 基本接口
```go
type Speaker interface {
    Speak() string
}
```

### 1.2 多方法接口
```go
type Shape interface {
    Area() float64
    Perimeter() float64
}
```

## 2. 接口实现

### 2.1 隐式实现
Go的接口是隐式实现的，不需要显式声明：

```go
type Dog struct {
    Name string
}

// Dog实现了Speaker接口（不需要声明implements）
func (d Dog) Speak() string {
    return d.Name + " says Woof!"
}

type Cat struct {
    Name string
}

func (c Cat) Speak() string {
    return c.Name + " says Meow!"
}
```

### 2.2 接口使用
```go
func makeSound(s Speaker) {
    fmt.Println(s.Speak())
}

func main() {
    dog := Dog{Name: "Buddy"}
    cat := Cat{Name: "Kitty"}

    makeSound(dog) // "Buddy says Woof!"
    makeSound(cat) // "Kitty says Meow!"
}
```

### 2.3 接口作为类型
```go
var s Speaker = Dog{Name: "Rex"}
fmt.Println(s.Speak())

// 接口切片
animals := []Speaker{
    Dog{Name: "Buddy"},
    Cat{Name: "Kitty"},
}

for _, animal := range animals {
    fmt.Println(animal.Speak())
}
```

## 3. 空接口

### 3.1 空接口定义
```go
interface{} // 空接口，可以持有任何类型的值
```

### 3.2 使用空接口
```go
func printAny(v interface{}) {
    fmt.Printf("值: %v, 类型: %T\n", v, v)
}

func main() {
    printAny(42)
    printAny("Hello")
    printAny(true)
    printAny(3.14)
}
```

### 3.3 空接口Map
```go
data := make(map[string]interface{})
data["name"] = "张三"
data["age"] = 25
data["scores"] = []int{90, 85, 92}
```

## 4. 类型断言

### 4.1 基本类型断言
```go
var i interface{} = "Hello"

s, ok := i.(string)
if ok {
    fmt.Println("字符串:", s)
} else {
    fmt.Println("不是字符串")
}
```

### 4.2 类型switch
```go
func checkType(v interface{}) {
    switch v.(type) {
    case int:
        fmt.Printf("整数: %d\n", v)
    case string:
        fmt.Printf("字符串: %s\n", v)
    case bool:
        fmt.Printf("布尔: %t\n", v)
    case float64:
        fmt.Printf("浮点数: %.2f\n", v)
    default:
        fmt.Printf("未知类型: %T\n", v)
    }
}

func main() {
    checkType(42)
    checkType("Hello")
    checkType(true)
    checkType(3.14)
}
```

## 5. 接口组合

### 5.1 接口嵌入
```go
type Reader interface {
    Read(p []byte) (n int, err error)
}

type Writer interface {
    Write(p []byte) (n int, err error)
}

// 组合接口
type ReadWriter interface {
    Reader
    Writer
}
```

### 5.2 接口组合示例
```go
type Animal interface {
    Speaker
    Mover
}

type Speaker interface {
    Speak() string
}

type Mover interface {
    Move() string
}

type Bird struct {
    Name string
}

func (b Bird) Speak() string {
    return b.Name + " chirps"
}

func (b Bird) Move() string {
    return b.Name + " flies"
}

func interact(a Animal) {
    fmt.Println(a.Speak())
    fmt.Println(a.Move())
}

func main() {
    bird := Bird{Name: "Robin"}
    interact(bird)
}
```

## 6. 常用标准库接口

### 6.1 fmt.Stringer
```go
type Stringer interface {
    String() string
}

type Person struct {
    Name string
    Age  int
}

func (p Person) String() string {
    return fmt.Sprintf("%s (%d岁)", p.Name, p.Age)
}

func main() {
    p := Person{Name: "张三", Age: 25}
    fmt.Println(p) // "张三 (25岁)"
}
```

### 6.2 error接口
```go
type error interface {
    Error() string
}

type ValidationError struct {
    Field   string
    Message string
}

func (e ValidationError) Error() string {
    return fmt.Sprintf("%s: %s", e.Field, e.Message)
}
```

### 6.3 sort.Interface
```go
type Interface interface {
    Len() int
    Less(i, j int) bool
    Swap(i, j int)
}

type ByAge []Person

func (a ByAge) Len() int           { return len(a) }
func (a ByAge) Less(i, j int) bool { return a[i].Age < a[j].Age }
func (a ByAge) Swap(i, j int)      { a[i], a[j] = a[j], a[i] }

import "sort"

people := []Person{
    {"Charlie", 30},
    {"Alice", 25},
    {"Bob", 35},
}
sort.Sort(ByAge(people))
```

## 7. 代码示例

### 7.1 多态计算
```go
package main

import (
    "fmt"
    "math"
)

type Shape interface {
    Area() float64
    Perimeter() float64
}

type Circle struct {
    Radius float64
}

func (c Circle) Area() float64 {
    return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
    return 2 * math.Pi * c.Radius
}

type Rectangle struct {
    Width, Height float64
}

func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Width + r.Height)
}

func printShapeInfo(s Shape) {
    fmt.Printf("面积: %.2f\n", s.Area())
    fmt.Printf("周长: %.2f\n", s.Perimeter())
}

func main() {
    circle := Circle{Radius: 5}
    rect := Rectangle{Width: 10, Height: 5}

    fmt.Println("圆形:")
    printShapeInfo(circle)

    fmt.Println("\n矩形:")
    printShapeInfo(rect)
}
```

### 7.2 插件系统
```go
package main

import "fmt"

type Plugin interface {
    Name() string
    Execute()
}

type LogPlugin struct{}

func (l LogPlugin) Name() string { return "Log Plugin" }
func (l LogPlugin) Execute()     { fmt.Println("记录日志...") }

type AuthPlugin struct{}

func (a AuthPlugin) Name() string { return "Auth Plugin" }
func (a AuthPlugin) Execute()     { fmt.Println("验证权限...") }

type App struct {
    plugins []Plugin
}

func (app *App) Register(p Plugin) {
    app.plugins = append(app.plugins, p)
}

func (app *App) Run() {
    for _, p := range app.plugins {
        fmt.Printf("执行插件: %s\n", p.Name())
        p.Execute()
    }
}

func main() {
    app := &App{}
    app.Register(LogPlugin{})
    app.Register(AuthPlugin{})
    app.Run()
}
```

## 课后练习

### 练习1：支付系统
定义一个Payment接口，实现支付宝、微信和银行卡三种支付方式。

### 练习2：文件处理器
定义一个FileProcessor接口，实现CSV、JSON和XML三种文件格式的读写。

### 练习3：通知系统
定义一个Notifier接口，实现邮件、短信和推送三种通知方式。

### 练习4：排序接口
为自定义类型实现sort.Interface接口，实现自定义排序。

## 参考资源
- [Go语言接口](https://golang.org/doc/effective_go#interfaces)
- [Go语言接口详解](https://golang.org/doc/effective_go#interface-names)

## 下一课预告
下一课我们将学习泛型，包括类型参数、类型约束和泛型函数。
