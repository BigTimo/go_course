# 第七课：结构体

## 前置知识
- 第07章：数据结构

## 学习目标
- 掌握结构体的定义和使用
- 理解结构体方法
- 学会区分指针接收者和值接收者
- 掌握结构体嵌入

## 1. 结构体定义

### 1.1 基本定义
```go
type Person struct {
    Name string
    Age  int
    City string
}
```

### 1.2 创建结构体实例
```go
// 方式1：按字段名赋值
p1 := Person{
    Name: "张三",
    Age:  25,
    City: "北京",
}

// 方式2：按顺序赋值
p2 := Person{"李四", 30, "上海"}

// 方式3：先声明后赋值
var p3 Person
p3.Name = "王五"
p3.Age = 28
p3.City = "广州"

// 方式4：使用new创建指针
p4 := new(Person)
p4.Name = "赵六"
```

### 1.3 匿名结构体
```go
// 不定义类型名
point := struct {
    X, Y int
}{10, 20}
fmt.Println(point.X, point.Y)
```

## 2. 结构体方法

### 2.1 值接收者方法
```go
type Rectangle struct {
    Width, Height float64
}

func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
    return 2 * (r.Width + r.Height)
}

rect := Rectangle{Width: 10, Height: 5}
fmt.Println("面积:", rect.Area())      // 50
fmt.Println("周长:", rect.Perimeter()) // 30
```

### 2.2 指针接收者方法
```go
type Counter struct {
    Value int
}

func (c *Counter) Increment() {
    c.Value++
}

func (c *Counter) Reset() {
    c.Value = 0
}

counter := &Counter{Value: 0}
counter.Increment()
counter.Increment()
fmt.Println(counter.Value) // 2
counter.Reset()
fmt.Println(counter.Value) // 0
```

### 2.3 值接收者 vs 指针接收者

| 特性 | 值接收者 | 指针接收者 |
|------|----------|------------|
| 是否修改原结构体 | 否 | 是 |
| 方法集 | 只有值方法 | 值方法 + 指针方法 |
| 性能 | 复制整个结构体 | 只复制指针 |

**选择原则：**
- 需要修改结构体状态时，使用指针接收者
- 结构体较大时，使用指针接收者避免复制
- 一致性：如果一个方法使用指针接收者，其他方法也应使用

## 3. 结构体嵌入

### 3.1 基本嵌入
```go
type Address struct {
    City    string
    Country string
}

type Employee struct {
    Name    string
    Age     int
    Address // 嵌入Address结构体
}

emp := Employee{
    Name: "张三",
    Age:  30,
    Address: Address{
        City:    "北京",
        Country: "中国",
    },
}

// 可以直接访问嵌入结构体的字段
fmt.Println(emp.City)    // "北京"
fmt.Println(emp.Address.City) // "北京"
```

### 3.2 方法继承
```go
type Animal struct {
    Name string
}

func (a Animal) Speak() string {
    return a.Name + " makes a sound"
}

type Dog struct {
    Animal
    Breed string
}

dog := Dog{
    Animal: Animal{Name: "Buddy"},
    Breed:  "Golden Retriever",
}

fmt.Println(dog.Speak()) // "Buddy makes a sound"
```

### 3.3 方法重写
```go
type Animal struct {
    Name string
}

func (a Animal) Speak() string {
    return a.Name + " makes a sound"
}

type Cat struct {
    Animal
}

func (c Cat) Speak() string {
    return c.Name + " says Meow"
}

cat := Cat{Animal: Animal{Name: "Kitty"}}
fmt.Println(cat.Speak()) // "Kitty says Meow"
```

## 4. 结构体标签（Tags）

```go
type User struct {
    ID       int    `json:"id"`
    Name     string `json:"name"`
    Email    string `json:"email,omitempty"`
    Password string `json:"-"`
}

import "encoding/json"

user := User{ID: 1, Name: "张三", Email: "zhangsan@example.com", Password: "secret"}
data, _ := json.Marshal(user)
fmt.Println(string(data))
// {"id":1,"name":"张三","email":"zhangsan@example.com"}
```

## 5. 构造函数模式

Go没有构造函数，通常使用New函数作为约定：

```go
type Config struct {
    Host string
    Port int
    Debug bool
}

func NewConfig(host string, port int) *Config {
    return &Config{
        Host:  host,
        Port:  port,
        Debug: false,
    }
}

config := NewConfig("localhost", 8080)
fmt.Println(config.Host, config.Port)
```

## 6. 代码示例

### 6.1 学生成绩管理
```go
package main

import "fmt"

type Student struct {
    Name    string
    Scores  map[string]int
}

func NewStudent(name string) *Student {
    return &Student{
        Name:   name,
        Scores: make(map[string]int),
    }
}

func (s *Student) AddScore(subject string, score int) {
    s.Scores[subject] = score
}

func (s *Student) Average() float64 {
    if len(s.Scores) == 0 {
        return 0
    }
    total := 0
    for _, score := range s.Scores {
        total += score
    }
    return float64(total) / float64(len(s.Scores))
}

func (s *Student) Display() {
    fmt.Printf("学生: %s\n", s.Name)
    for subject, score := range s.Scores {
        fmt.Printf("  %s: %d\n", subject, score)
    }
    fmt.Printf("  平均分: %.2f\n", s.Average())
}

func main() {
    student := NewStudent("张三")
    student.AddScore("语文", 90)
    student.AddScore("数学", 85)
    student.AddScore("英语", 92)
    student.Display()
}
```

## 课后练习

### 练习1：图书管理
定义一个Book结构体，包含标题、作者、ISBN和价格字段，并实现显示和折扣计算方法。

### 练习2：银行账户
创建一个BankAccount结构体，实现存款、取款和查询余额功能，确保余额不能为负。

### 练习3：形状接口
定义Circle和Rectangle结构体，为它们实现Area和Perimeter方法。

### 练习4：链表
使用结构体实现一个简单的单链表，支持插入、删除和遍历操作。

## 参考资源
- [Go语言结构体](https://golang.org/doc/effective_go#composite-types)
- [Go语言方法](https://golang.org/doc/effective_go#methods)
- [Go语言嵌入](https://golang.org/doc/effective_go#embedding)

## 下一课预告
下一课我们将学习接口，理解Go语言的多态实现方式。
