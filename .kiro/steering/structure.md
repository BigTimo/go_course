# Project Structure

## Organization Philosophy

**章节编号式**：按学习顺序用两位数字编号，每章独立目录。

## Directory Patterns

### 章节目录
**Location**: `/{NN}-{topic-name}/`  
**Purpose**: 每个章节的学习内容  
**Naming**: 两位数字前缀 + kebab-case 主题名，如 `09-concurrency`、`14-database`  
**Content**: 目录下包含 `README.md`（主要内容），可能含 `main.go`（示例代码）

### 章节划分
- `01`–`03`: 入门基础（简介、环境搭建、基础语法）
- `04`–`06`: 核心概念（流程控制、函数、测试基础）
- `07`–`10`: 数据与类型（数据结构、结构体、接口、泛型）
- `11`–`13`: 工程化与高级特性（包和模块、错误处理、并发编程）
- `14`–`17`: 实战项目（文件、网络、数据库、综合项目）

## Naming Conventions

- **目录**: `NN-kebab-case`（如 `05-functions`）
- **内容文件**: `README.md`（章节主文档）
- **示例代码**: `main.go`（可运行示例）
- **语言**: 简体中文

## Code Organization Principles

- 每章自包含，不跨章引用
- 代码示例内嵌于 README.md 的代码块中
- 独立的 `.go` 文件用于可运行的完整示例

---
_Document patterns, not file trees. New files following patterns shouldn't require updates_