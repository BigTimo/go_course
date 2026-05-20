# Requirements Document

## Project Description (Input)
Go课程内容生成 - 规范化 Go 语言课程章节内容的生成流程

## Introduction

本需求文档基于对现有 15 章 Go 语言课程的全面分析，识别出课程设计中的优势与问题，并提出改进方案。

### 现有课程评估

**整体评价**：课程结构合理，从入门到实战循序渐进，每章格式统一，配有 4 道练习题。但存在以下关键问题：

| 问题类型 | 严重程度 | 涉及章节 |
|---------|---------|---------|
| 内容重复 | 中 | 03/06 字符串处理、02/11 Go Modules、13/15 RESTful API |
| 缺失主题 | 高 | 测试、泛型、Context、日志 |
| 超前引用 | 低 | 01 预览并发、04 使用 interface{}、05 引入 error |
| 过时内容 | 中 | 13 使用已归档的 Gorilla Mux |

## Boundary Context

- **In scope**: 课程章节结构优化、内容去重、缺失主题补充、章节顺序调整
- **Out of scope**: 课程内容的详细编写、代码示例的具体实现
- **Adjacent expectations**: steering 文件可能需要同步更新（structure.md 的章节划分）

## Requirements

### Requirement 1: 消除跨章节内容重复
**Objective:** 作为课程学习者，我希望每章内容不重复，以便高效学习不困惑。

#### Acceptance Criteria
1. When 第03章已覆盖 strconv 包和 strings 包基础操作，the 第06章 shall 仅深入讲解切片、映射的高级用法，不再重复 strconv/strings 内容
2. When 第02章已介绍 Go Modules 基础用法，the 第11章 shall 专注于模块的高级概念（版本管理、replace 指令、私有模块），不再重复 go mod init 等基础操作
3. When 第13章已完整实现 RESTful API，the 第15章 shall 使用不同的项目示例（如任务管理系统替代 Todo API），避免内容重复
4. The 课程内容 shall 在每章开头标注"前置知识"，明确依赖关系，减少不必要的重复讲解

### Requirement 2: 补充缺失的核心主题
**Objective:** 作为课程学习者，我希望学到 Go 语言的核心特性（测试、泛型、Context），以便具备实际开发能力。

#### Acceptance Criteria
1. The 课程 shall 新增"测试"章节，覆盖 testing 包、表驱动测试、基准测试、测试覆盖率
2. The 课程 shall 新增"泛型"章节，覆盖类型参数、类型约束、泛型函数和泛型类型
3. The "并发编程"章节 shall 补充 Context 包的内容（context.Background、context.WithCancel、context.WithTimeout、context.WithValue）
4. The "基础语法"或"函数"章节 shall 补充标准 log 包和 log/slog 结构化日志的基础用法

### Requirement 3: 优化章节顺序
**Objective:** 作为课程学习者，我希望章节顺序符合认知递进，以便顺畅地建立知识体系。

#### Acceptance Criteria
1. When "测试"章节被添加，the 测试章节 shall 放在"函数"（第05章）之后、"数据结构"（第06章）之前，使学生尽早养成测试习惯
2. When "泛型"章节被添加，the 泛型章节 shall 放在"接口"（第08章）之后，因为泛型依赖类型系统和接口约束的理解
3. The "包和模块"章节 shall 从当前第11章位置前移至"错误处理"之前，因为包管理是更基础的概念
4. The "错误处理"章节 shall 放在"包和模块"之后、"并发编程"之前，因为错误处理不依赖包管理的深入知识

### Requirement 4: 消除超前引用
**Objective:** 作为课程初学者，我希望每个概念在使用前已被讲解，以便理解代码时不感到困惑。

#### Acceptance Criteria
1. When 第01章预览 goroutine 和 channel，the 预览内容 shall 标注"后续第X章详解"，明确这是预览而非正式教学
2. When 第04章的 switch 示例使用 interface{}，the 示例 shall 添加注释说明"interface{} 将在第X章详解，此处仅用于演示 switch 语法"
3. When 第05章引入 errors.New，the 引入方式 shall 作为"错误处理预览"明确标注，而非默认读者已理解
4. The 课程 shall 在每章的"前置知识"中列出需要的已学章节，帮助读者定位

### Requirement 5: 更新过时的第三方库引用
**Objective:** 作为课程学习者，我希望学到当前主流的工具和库，以便技能不过时。

#### Acceptance Criteria
1. When 第13章使用 Gorilla Mux 作为路由库，the 内容 shall 替换为 Go 1.22+ 标准库 ServeMux（支持方法路由）或推荐活跃维护的 chi 库
2. The 第13章 shall 保留对 Gorilla Mux 的简要提及，说明其历史地位和归档状态
3. When 引入第三方库，the 内容 shall 标注库的维护状态和推荐替代方案

### Requirement 6: 统一章节内容模板
**Objective:** 作为课程维护者，我希望每章遵循统一模板，以便保持一致性和可维护性。

#### Acceptance Criteria
1. The 每章 README.md shall 遵循以下结构：学习目标 → 前置知识 → 知识点讲解 → 代码示例 → 练习题 → 参考资源
2. The 每章练习题 shall 保持 4 道，难度从易到难递进
3. The 代码示例 shall 使用完整可运行的 package main 格式，包含必要的 import 语句
4. The 每章学习目标 shall 控制在 3-5 个要点，避免过于宽泛

### Requirement 7: 调整后的推荐章节顺序
**Objective:** 作为课程设计者，我希望明确推荐的章节排列顺序，以便实施重构。

#### Acceptance Criteria
1. The 推荐章节顺序 shall 为：
   - 01 Go语言简介
   - 02 开发环境搭建
   - 03 基础语法
   - 04 流程控制
   - 05 函数
   - **06 测试基础**（新增）
   - 07 数据结构
   - 08 结构体
   - 09 接口
   - **10 泛型**（新增）
   - 11 包和模块（从原11前移）
   - 12 错误处理（从原10后移）
   - 13 并发编程（含 Context）
   - 14 文件操作
   - 15 网络编程
   - 16 数据库操作
   - 17 综合项目
2. When 章节顺序调整，the 原有章节的目录编号 shall 全部更新以反映新顺序
3. The 调整后的课程 shall 保持从基础到实战的渐进式结构
