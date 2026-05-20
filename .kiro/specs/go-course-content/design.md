# Technical Design Document

## Overview
**Purpose**: 优化现有 Go 语言课程结构，消除内容重复，补充缺失主题，调整章节顺序，使课程更完整、更符合认知规律。
**Users**: 课程学习者（Go 初学者）、课程维护者
**Impact**: 将现有 15 章课程扩展为 17 章，调整章节编号和顺序，更新部分内容。

### Goals
- 消除跨章节内容重复（03/06、02/11、13/15）
- 补充缺失的核心主题（测试、泛型、Context）
- 优化章节顺序，确保前置知识链完整
- 统一章节内容模板，标注前置知识
- 更新过时的第三方库引用（Gorilla Mux）

### Non-Goals
- 不重新编写课程的详细内容（仅做结构调整和标注）
- 不改变课程的整体教学风格和难度梯度
- 不添加超出课程范围的高级主题（如反射、CGO）

## Boundary Commitments

### This Spec Owns
- 章节目录结构和编号
- 章节顺序和依赖关系
- 章节内容模板（前置知识标注）
- 第三方库引用的更新

### Out of Boundary
- 章节内容的详细编写和代码示例
- 练习题的具体设计
- 课程发布和推广

### Allowed Dependencies
- 现有 15 章课程内容（输入）
- Go 语言官方文档（参考）
- steering 文件（项目规范）

### Revalidation Triggers
- Go 语言版本重大更新（如泛型语法变化）
- 章节内容发生实质性变更
- steering 文件更新

## Architecture

### Existing Architecture Analysis
现有课程采用渐进式结构：
- 入门基础（01-03）→ 核心概念（04-06）→ 面向对象（07-08）→ 高级特性（09-11）→ 实战项目（12-15）
- 每章遵循统一模板：学习目标 → 知识点讲解 → 代码示例 → 练习题

### Architecture Pattern & Boundary Map

```mermaid
graph TB
    subgraph 入门基础
        A[01 Go语言简介]
        B[02 开发环境搭建]
        C[03 基础语法]
    end

    subgraph 核心概念
        D[04 流程控制]
        E[05 函数]
        F[06 测试基础-新增]
    end

    subgraph 数据与类型
        G[07 数据结构]
        H[08 结构体]
        I[09 接口]
        J[10 泛型-新增]
    end

    subgraph 工程化
        K[11 包和模块]
        L[12 错误处理]
    end

    subgraph 高级特性
        M[13 并发编程-含Context]
    end

    subgraph 实战项目
        N[14 文件操作]
        O[15 网络编程]
        P[16 数据库操作]
        Q[17 综合项目]
    end

    A --> B --> C --> D --> E --> F --> G --> H --> I --> J --> K --> L --> M --> N --> O --> P --> Q
```

### Technology Stack

| Layer | Choice / Version | Role in Feature | Notes |
|-------|------------------|-----------------|-------|
| Content Format | Markdown | 章节内容载体 | README.md per chapter |
| Language | Go 1.22+ | 代码示例语言 | 需支持 ServeMux 方法路由 |
| Structure | 目录编号式 | 章节组织方式 | NN-kebab-case |

## File Structure Plan

### Directory Structure
```
go_course/
├── 01-introduction/          # Go语言简介
├── 02-setup/                 # 开发环境搭建
├── 03-basic-syntax/          # 基础语法
├── 04-control-flow/          # 流程控制
├── 05-functions/             # 函数
├── 06-testing/               # 测试基础（新增）
├── 07-data-structures/       # 数据结构（原06）
├── 08-structs/               # 结构体（原07）
├── 09-interfaces/            # 接口（原08）
├── 10-generics/              # 泛型（新增）
├── 11-packages/              # 包和模块（原11）
├── 12-error-handling/        # 错误处理（原10）
├── 13-concurrency/           # 并发编程（原09，补充Context）
├── 14-file-operations/       # 文件操作（原12）
├── 15-networking/            # 网络编程（原13）
├── 16-database/              # 数据库操作（原14）
└── 17-projects/              # 综合项目（原15）
```

### Modified Files
- **所有章节目录** — 重命名以反映新顺序（如 `06-data-structures` → `07-data-structures`）
- **所有 README.md** — 添加"前置知识"标注
- **03-basic-syntax/README.md** — 精简 strconv/strings 内容，标注为 06 章前置
- **07-data-structures/README.md** — 移除 strconv/strings 重复内容
- **02-setup/README.md** — 保留 Go Modules 基础操作
- **11-packages/README.md** — 专注高级模块概念，不重复基础操作
- **13-concurrency/README.md** — 补充 Context 包内容
- **15-networking/README.md** — 替换 Gorilla Mux 为 Go 1.22+ ServeMux
- **17-projects/README.md** — 使用新项目示例替代 Todo API

## System Flows

### 章节迁移流程

```mermaid
flowchart TD
    A[备份原始课程] --> B[创建新章节目录]
    B --> C[迁移章节内容]
    C --> D[添加前置知识标注]
    D --> E[消除内容重复]
    E --> F[补充缺失主题]
    F --> G[更新第三方库引用]
    G --> H[验证代码示例]
    H --> I[更新 steering 文件]
```

### 内容去重策略

```mermaid
flowchart LR
    A[识别重复内容] --> B{重复类型}
    B -->|基础 vs 高级| C[基础章保留，高级章引用]
    B -->|实操 vs 概念| D[实操章保留，概念章深化]
    B -->|示例重复| E[使用不同项目示例]
```

## Requirements Traceability

| Requirement | Summary | Components | Interfaces | Flows |
|-------------|---------|------------|------------|-------|
| 1.1 | 03/06 内容去重 | 03-basic-syntax, 07-data-structures | 前置知识标注 | 内容去重策略 |
| 1.2 | 02/11 内容去重 | 02-setup, 11-packages | 前置知识标注 | 内容去重策略 |
| 1.3 | 13/15 内容去重 | 15-networking, 17-projects | 项目示例替换 | 内容去重策略 |
| 1.4 | 前置知识标注 | 所有章节 | 前置知识标注 | — |
| 2.1 | 新增测试章节 | 06-testing | 章节模板 | 章节迁移流程 |
| 2.2 | 新增泛型章节 | 10-generics | 章节模板 | 章节迁移流程 |
| 2.3 | 补充 Context | 13-concurrency | 章节扩展 | 章节迁移流程 |
| 2.4 | 补充日志 | 03-basic-syntax 或 05-functions | 章节扩展 | 章节迁移流程 |
| 3.1 | 测试章节位置 | 06-testing | 章节顺序 | 章节迁移流程 |
| 3.2 | 泛型章节位置 | 10-generics | 章节顺序 | 章节迁移流程 |
| 3.3 | 包管理前移 | 11-packages | 章节顺序 | 章节迁移流程 |
| 3.4 | 错误处理后移 | 12-error-handling | 章节顺序 | 章节迁移流程 |
| 4.1-4.4 | 消除超前引用 | 01, 04, 05 | 前置知识标注 | — |
| 5.1-5.3 | 更新第三方库 | 15-networking | ServeMux 替换 | — |
| 6.1-6.4 | 统一章节模板 | 所有章节 | 章节模板 | — |
| 7.1-7.3 | 推荐章节顺序 | 所有章节 | 目录结构 | 章节迁移流程 |

## Components and Interfaces

| Component | Domain/Layer | Intent | Req Coverage | Key Dependencies | Contracts |
|-----------|--------------|--------|--------------|------------------|-----------|
| Chapter Template | 结构 | 定义统一的章节格式 | 6.1-6.4 | — | 模板规范 |
| Prerequisites Marker | 结构 | 标注每章的前置知识 | 1.4, 4.1-4.4 | 章节顺序 | 标注格式 |
| Content Deduplicator | 内容 | 消除跨章节重复 | 1.1-1.3 | 重复内容识别 | 去重策略 |
| Chapter Sequencer | 结构 | 管理章节顺序和编号 | 3.1-3.4, 7.1-7.3 | 章节依赖图 | 顺序规范 |

### Chapter Template（章节模板）

**Responsibilities & Constraints**
- 定义每章 README.md 的标准结构
- 确保所有章节遵循统一格式
- 包含前置知识标注位置

**Template Structure**:
```markdown
# 第X章：{章节标题}

## 前置知识
- 第Y章：{依赖章节标题}

## 学习目标
- 目标1
- 目标2
- 目标3

## 知识点讲解
### X.1 {主题1}
### X.2 {主题2}

## 代码示例
## 练习题
## 参考资源
```

### Prerequisites Marker（前置知识标注）

**Format**:
```markdown
## 前置知识
- 第05章：函数（需要理解函数定义和调用）
- 第08章：结构体（需要理解结构体方法）
```

**Rules**:
- 每章必须标注前置知识（可为空）
- 前置知识指向已学章节，不指向后续章节
- 标注格式统一为：`- 第XX章：{章节标题}（{简要说明}）`

### Content Deduplicator（内容去重策略）

**Strategy by Overlap Type**:
| 重复内容 | 保留章节 | 处理方式 |
|---------|---------|---------|
| strconv 包基础 | 03-basic-syntax | 07-data-structures 仅讲高级用法 |
| strings 包基础 | 03-basic-syntax | 07-data-structures 移除重复 |
| Go Modules 基础 | 02-setup | 11-packages 专注高级概念 |
| RESTful API 实现 | 15-networking | 17-projects 使用新项目 |

## Data Models

### 章节元数据模型
```
Chapter:
  - number: int (章节编号，01-17)
  - title: string (章节标题)
  - directory: string (目录名，如 "06-testing")
  - prerequisites: list<int> (前置知识章节编号列表)
  - topics: list<string> (主要知识点)
  - is_new: bool (是否为新增章节)
  - original_number: int|null (原始章节编号，用于迁移)
```

### 章节依赖图
```mermaid
graph LR
    01 --> 02 --> 03 --> 04 --> 05 --> 06
    06 --> 07 --> 08 --> 09 --> 10
    10 --> 11 --> 12 --> 13
    13 --> 14 --> 15 --> 16 --> 17

    05 -.->|函数知识| 06
    08 -.->|接口知识| 10
    13 -.->|并发知识| 14
```

## Error Handling

### 迁移错误处理
- **目录重命名失败** — 保留原始目录，记录错误日志
- **内容迁移丢失** — 使用备份恢复，重新迁移
- **前置知识链断裂** — 生成依赖图验证，修复断裂点

### 内容质量保障
- **代码示例不可运行** — 逐一验证，标记需要更新的示例
- **知识点遗漏** — 对比原始章节，确保无遗漏

## Testing Strategy

### 结构验证
- 验证目录编号连续性（01-17，无跳跃）
- 验证前置知识引用的有效性（引用的章节存在）
- 验证无循环依赖

### 内容验证
- 验证每章遵循统一模板
- 验证前置知识标注的准确性
- 验证代码示例的可运行性（Go 1.22+）

### 迁移验证
- 验证原始内容无丢失
- 验证重复内容已消除
- 验证新增章节内容完整
