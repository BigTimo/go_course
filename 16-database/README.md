# 第十四课：数据库操作

## 前置知识
- 第15章：网络编程

## 学习目标
- 掌握database/sql包的使用
- 学会连接MySQL和PostgreSQL
- 理解CRUD操作
- 掌握事务处理

## 1. database/sql包

### 1.1 数据库驱动
Go标准库提供了database/sql包，但需要第三方驱动来连接具体数据库。

常用驱动：
- MySQL: `github.com/go-sql-driver/mysql`
- PostgreSQL: `github.com/lib/pq`
- SQLite: `github.com/mattn/go-sqlite3`

### 1.2 安装驱动
```bash
# MySQL驱动
go get github.com/go-sql-driver/mysql

# PostgreSQL驱动
go get github.com/lib/pq
```

## 2. 连接数据库

### 2.1 MySQL连接
```go
import (
    "database/sql"
    "fmt"
    _ "github.com/go-sql-driver/mysql"
)

func main() {
    // DSN: username:password@tcp(host:port)/dbname
    dsn := "root:password@tcp(localhost:3306)/testdb?parseTime=true"
    db, err := sql.Open("mysql", dsn)
    if err != nil {
        fmt.Println("连接错误:", err)
        return
    }
    defer db.Close()

    // 测试连接
    if err := db.Ping(); err != nil {
        fmt.Println("Ping错误:", err)
        return
    }

    fmt.Println("数据库连接成功")
}
```

### 2.2 PostgreSQL连接
```go
import (
    "database/sql"
    "fmt"
    _ "github.com/lib/pq"
)

func main() {
    // DSN: host=localhost port=5432 user=postgres password=password dbname=testdb sslmode=disable
    dsn := "host=localhost port=5432 user=postgres password=password dbname=testdb sslmode=disable"
    db, err := sql.Open("postgres", dsn)
    if err != nil {
        fmt.Println("连接错误:", err)
        return
    }
    defer db.Close()

    if err := db.Ping(); err != nil {
        fmt.Println("Ping错误:", err)
        return
    }

    fmt.Println("数据库连接成功")
}
```

### 2.3 连接池配置
```go
db, err := sql.Open("mysql", dsn)
if err != nil {
    log.Fatal(err)
}

// 设置最大打开连接数
db.SetMaxOpenConns(25)

// 设置最大空闲连接数
db.SetMaxIdleConns(5)

// 设置连接最大生命周期
db.SetConnMaxLifetime(5 * time.Minute)

// 设置空闲连接最大生命周期
db.SetConnMaxIdleTime(1 * time.Minute)
```

## 3. 查询操作

### 3.1 查询单行
```go
type User struct {
    ID    int
    Name  string
    Email string
    Age   int
}

func getUserByID(db *sql.DB, id int) (*User, error) {
    var user User
    query := "SELECT id, name, email, age FROM users WHERE id = ?"
    err := db.QueryRow(query, id).Scan(&user.ID, &user.Name, &user.Email, &user.Age)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("用户 %d 不存在", id)
        }
        return nil, err
    }
    return &user, nil
}
```

### 3.2 查询多行
```go
func getAllUsers(db *sql.DB) ([]User, error) {
    query := "SELECT id, name, email, age FROM users"
    rows, err := db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var users []User
    for rows.Next() {
        var user User
        if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Age); err != nil {
            return nil, err
        }
        users = append(users, user)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return users, nil
}
```

### 3.3 带条件查询
```go
func getUsersByAge(db *sql.DB, minAge, maxAge int) ([]User, error) {
    query := "SELECT id, name, email, age FROM users WHERE age BETWEEN ? AND ?"
    rows, err := db.Query(query, minAge, maxAge)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var users []User
    for rows.Next() {
        var user User
        if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Age); err != nil {
            return nil, err
        }
        users = append(users, user)
    }

    return users, rows.Err()
}
```

## 4. 插入操作

### 4.1 插入单条记录
```go
func createUser(db *sql.DB, user *User) (int64, error) {
    query := "INSERT INTO users (name, email, age) VALUES (?, ?, ?)"
    result, err := db.Exec(query, user.Name, user.Email, user.Age)
    if err != nil {
        return 0, err
    }

    id, err := result.LastInsertId()
    if err != nil {
        return 0, err
    }

    return id, nil
}
```

### 4.2 插入多条记录
```go
func createUsers(db *sql.DB, users []User) error {
    query := "INSERT INTO users (name, email, age) VALUES (?, ?, ?)"
    stmt, err := db.Prepare(query)
    if err != nil {
        return err
    }
    defer stmt.Close()

    for _, user := range users {
        _, err := stmt.Exec(user.Name, user.Email, user.Age)
        if err != nil {
            return err
        }
    }

    return nil
}
```

## 5. 更新操作

### 5.1 更新单条记录
```go
func updateUser(db *sql.DB, user *User) error {
    query := "UPDATE users SET name = ?, email = ?, age = ? WHERE id = ?"
    result, err := db.Exec(query, user.Name, user.Email, user.Age, user.ID)
    if err != nil {
        return err
    }

    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return err
    }

    if rowsAffected == 0 {
        return fmt.Errorf("用户 %d 不存在", user.ID)
    }

    return nil
}
```

## 6. 删除操作

### 6.1 删除记录
```go
func deleteUser(db *sql.DB, id int) error {
    query := "DELETE FROM users WHERE id = ?"
    result, err := db.Exec(query, id)
    if err != nil {
        return err
    }

    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return err
    }

    if rowsAffected == 0 {
        return fmt.Errorf("用户 %d 不存在", id)
    }

    return nil
}
```

## 7. 事务处理

### 7.1 基本事务
```go
func transferMoney(db *sql.DB, fromID, toID int, amount float64) error {
    tx, err := db.Begin()
    if err != nil {
        return err
    }

    // 扣除发送方余额
    _, err = tx.Exec("UPDATE accounts SET balance = balance - ? WHERE id = ?", amount, fromID)
    if err != nil {
        tx.Rollback()
        return err
    }

    // 增加接收方余额
    _, err = tx.Exec("UPDATE accounts SET balance = balance + ? WHERE id = ?", amount, toID)
    if err != nil {
        tx.Rollback()
        return err
    }

    // 提交事务
    return tx.Commit()
}
```

### 7.2 事务中的查询
```go
func createUserWithProfile(db *sql.DB, name, email, bio string) error {
    tx, err := db.Begin()
    if err != nil {
        return err
    }

    // 创建用户
    result, err := tx.Exec("INSERT INTO users (name, email) VALUES (?, ?)", name, email)
    if err != nil {
        tx.Rollback()
        return err
    }

    userID, err := result.LastInsertId()
    if err != nil {
        tx.Rollback()
        return err
    }

    // 创建用户资料
    _, err = tx.Exec("INSERT INTO profiles (user_id, bio) VALUES (?, ?)", userID, bio)
    if err != nil {
        tx.Rollback()
        return err
    }

    return tx.Commit()
}
```

## 8. 代码示例

### 8.1 数据库操作封装
```go
package main

import (
    "database/sql"
    "fmt"
    "log"
    "time"

    _ "github.com/go-sql-driver/mysql"
)

type User struct {
    ID        int       `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    Age       int       `json:"age"`
    CreatedAt time.Time `json:"created_at"`
}

type UserDB struct {
    db *sql.DB
}

func NewUserDB(dsn string) (*UserDB, error) {
    db, err := sql.Open("mysql", dsn)
    if err != nil {
        return nil, err
    }

    if err := db.Ping(); err != nil {
        return nil, err
    }

    return &UserDB{db: db}, nil
}

func (udb *UserDB) Close() error {
    return udb.db.Close()
}

func (udb *UserDB) Create(user *User) (int64, error) {
    query := "INSERT INTO users (name, email, age) VALUES (?, ?, ?)"
    result, err := udb.db.Exec(query, user.Name, user.Email, user.Age)
    if err != nil {
        return 0, err
    }
    return result.LastInsertId()
}

func (udb *UserDB) GetByID(id int) (*User, error) {
    var user User
    query := "SELECT id, name, email, age, created_at FROM users WHERE id = ?"
    err := udb.db.QueryRow(query, id).Scan(
        &user.ID, &user.Name, &user.Email, &user.Age, &user.CreatedAt,
    )
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("用户 %d 不存在", id)
        }
        return nil, err
    }
    return &user, nil
}

func (udb *UserDB) GetAll() ([]User, error) {
    query := "SELECT id, name, email, age, created_at FROM users"
    rows, err := udb.db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var users []User
    for rows.Next() {
        var user User
        if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Age, &user.CreatedAt); err != nil {
            return nil, err
        }
        users = append(users, user)
    }
    return users, rows.Err()
}

func (udb *UserDB) Update(user *User) error {
    query := "UPDATE users SET name = ?, email = ?, age = ? WHERE id = ?"
    result, err := udb.db.Exec(query, user.Name, user.Email, user.Age, user.ID)
    if err != nil {
        return err
    }
    rowsAffected, _ := result.RowsAffected()
    if rowsAffected == 0 {
        return fmt.Errorf("用户 %d 不存在", user.ID)
    }
    return nil
}

func (udb *UserDB) Delete(id int) error {
    query := "DELETE FROM users WHERE id = ?"
    result, err := udb.db.Exec(query, id)
    if err != nil {
        return err
    }
    rowsAffected, _ := result.RowsAffected()
    if rowsAffected == 0 {
        return fmt.Errorf("用户 %d 不存在", id)
    }
    return nil
}

func main() {
    dsn := "root:password@tcp(localhost:3306)/testdb?parseTime=true"
    udb, err := NewUserDB(dsn)
    if err != nil {
        log.Fatal(err)
    }
    defer udb.Close()

    // 创建用户
    user := &User{Name: "张三", Email: "zhangsan@example.com", Age: 25}
    id, err := udb.Create(user)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("创建用户成功，ID: %d\n", id)

    // 查询用户
    user, err = udb.GetByID(int(id))
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("查询到用户: %+v\n", user)
}
```

## 课后练习

### 练习1：数据库连接
连接MySQL或PostgreSQL数据库，测试连接是否成功。

### 练习2：CRUD操作
实现一个完整的学生信息管理系统的CRUD操作。

### 练习3：事务处理
实现一个转账功能，使用事务确保数据一致性。

### 练习4：查询优化
为查询添加分页功能，支持LIMIT和OFFSET。

## 参考资源
- [database/sql文档](https://pkg.go.dev/database/sql)
- [MySQL驱动](https://github.com/go-sql-driver/mysql)
- [PostgreSQL驱动](https://github.com/lib/pq)
- [Go数据库操作最佳实践](https://go.dev/doc/database/)

## 下一课预告
下一课我们将进行综合项目实战，包括命令行工具、Web应用和微服务基础。
