# Technology Stack

## Architecture

教学课程项目，以 Markdown 文档为主体，代码示例嵌入 README 中。

## Core Technologies

- **Language**: Go (Golang)
- **Content Format**: Markdown (README.md per chapter)
- **Content Language**: 简体中文

## Key Libraries

课程覆盖的 Go 标准库核心包：
- `fmt`, `os`, `io` — 基础 I/O
- `net/http` — 网络编程
- `database/sql` — 数据库操作
- `sync` — 并发同步原语
- `encoding/json`, `encoding/csv` — 数据序列化

## Development Standards

### Content Structure
每章 README.md 遵循固定模板：
1. 学习目标（bullet list）
2. 知识点分节讲解（H2/H3 层级）
3. 代码示例（Go 代码块）
4. 练习题/总结

### Code Examples
- 使用完整可运行的 `package main` 示例
- 包含必要的 `import` 语句
- 使用 `fmt.Println` 展示输出

## Common Commands

```bash
# 运行某章示例
cd 09-concurrency && go run main.go

# 初始化 Go 模块
go mod init <module-name>
```

---
_Document standards and patterns, not every dependency_