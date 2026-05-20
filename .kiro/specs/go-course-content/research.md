# Research & Design Decisions Template

---
**Purpose**: Capture discovery findings, architectural investigations, and rationale that inform the technical design.

**Usage**:
- Log research activities and outcomes during the discovery phase.
- Document design decision trade-offs that are too detailed for `design.md`.
- Provide references and evidence for future audits or reuse.
---

## Summary
- **Feature**: `go-course-content`
- **Discovery Scope**: Extension（现有课程结构优化）
- **Key Findings**:
  - 现有 15 章课程结构整体合理，但存在内容重复（03/06、02/11、13/15）和缺失主题（测试、泛型、Context）
  - 推荐扩展为 17 章，新增测试基础和泛型章节，并发编程补充 Context 内容
  - 章节顺序需调整：测试前移至函数后、泛型放在接口后、包管理前移至错误处理前

## Research Log

### 课程结构分析
- **Context**: 需要评估现有 15 章课程的结构合理性和内容完整性
- **Sources Consulted**: 逐章阅读 README.md，对比 Go 语言官方教程和主流课程结构
- **Findings**:
  - 课程采用渐进式结构（入门→核心→面向对象→高级→实战），符合认知规律
  - 每章格式统一（学习目标→讲解→示例→练习），一致性好
  - 但存在 3 处内容重复和 4 个缺失主题
- **Implications**: 需要在保持整体结构的前提下进行局部优化

### Go 语言课程最佳实践
- **Context**: 需要确定测试、泛型、Context 等主题的最佳插入位置
- **Sources Consulted**: Go 官方教程、主流 Go 课程（Coursera、Udemy、极客时间）
- **Findings**:
  - 测试通常在函数之后引入，因为测试需要函数知识
  - 泛型（Go 1.18+）依赖类型系统和接口约束的理解，应放在接口之后
  - Context 包是并发编程的核心配套，应与 goroutine/channel 同章或紧随其后
  - 日志（log/slog）通常在基础语法或函数章节引入
- **Implications**: 章节顺序调整需确保前置知识链完整

### 内容去重策略
- **Context**: 需要消除 03/06、02/11、13/15 之间的内容重复
- **Sources Consulted**: 逐章对比重叠内容
- **Findings**:
  - 03/06 重复：strconv 包、strings 包基础操作（解决方案：03 章保留基础，06 章仅讲高级用法）
  - 02/11 重复：Go Modules 基础操作（解决方案：02 章保留实操，11 章讲高级概念）
  - 13/15 重复：RESTful API 实现（解决方案：15 章使用不同项目示例）
- **Implications**: 每章需标注"前置知识"，明确知识边界

### 第三方库更新
- **Context**: 第 13 章使用的 Gorilla Mux 已归档
- **Sources Consulted**: Gorilla Mux GitHub（已归档）、Go 1.22+ ServeMux 文档、chi 库文档
- **Findings**:
  - Gorilla Mux 于 2022 年归档，不再维护
  - Go 1.22+ 标准库 ServeMux 已支持方法路由（`GET /path`、`POST /path`）
  - chi 是活跃维护的轻量级替代方案
- **Implications**: 推荐使用 Go 1.22+ 标准库 ServeMux，保留 Gorilla Mux 的历史说明

## Architecture Pattern Evaluation

| Option | Description | Strengths | Risks / Limitations | Notes |
|--------|-------------|-----------|---------------------|-------|
| 保持 15 章 | 仅优化现有章节内容 | 改动最小 | 缺失主题无法补充 | 不推荐 |
| 扩展为 17 章 | 新增测试和泛型章节 | 完整覆盖核心特性 | 章节增多，学习时间增加 | **推荐** |
| 扩展为 18+ 章 | 新增测试、泛型、Context、日志独立章节 | 主题独立 | 章节过多，内容碎片化 | 不推荐 |

## Design Decisions

### Decision: 扩展为 17 章结构
- **Context**: 现有 15 章缺失测试和泛型两个核心主题
- **Alternatives Considered**:
  1. 保持 15 章，将测试/泛型融入现有章节 — 内容会过于拥挤
  2. 扩展为 18+ 章，每个缺失主题独立成章 — 章节过多
- **Selected Approach**: 扩展为 17 章，新增测试基础（第 06 章）和泛型（第 10 章），Context 并入并发编程章
- **Rationale**: 测试和泛型是 Go 语言的核心特性，需要独立章节深入讲解；Context 与并发编程紧密相关，合并更合理
- **Trade-offs**: 学习时间略增，但知识完整性显著提升
- **Follow-up**: 验证新章节的前置知识链是否完整

### Decision: 章节顺序调整方案
- **Context**: 现有章节顺序存在认知递进问题
- **Alternatives Considered**:
  1. 仅新增章节，不调整顺序 — 部分前置知识链不完整
  2. 大幅重排所有章节 — 改动过大，风险高
- **Selected Approach**: 局部调整——测试前移至函数后、泛型放在接口后、包管理前移至错误处理前
- **Rationale**: 保持整体渐进结构，仅调整有明确依赖关系的章节
- **Trade-offs**: 需要重新编号目录，但学习体验显著改善
- **Follow-up**: 验证调整后的章节依赖关系

### Decision: 内容去重策略
- **Context**: 03/06、02/11、13/15 存在内容重复
- **Alternatives Considered**:
  1. 完全删除重复内容 — 可能导致知识断点
  2. 保留重复但标注来源 — 增加维护负担
- **Selected Approach**: 每章标注"前置知识"，明确知识边界，避免不必要的重复讲解
- **Rationale**: 前置知识标注既减少重复，又保持知识连贯性
- **Trade-offs**: 需要逐章添加前置知识标注
- **Follow-up**: 验证前置知识标注的准确性

### Decision: Gorilla Mux 替换方案
- **Context**: Gorilla Mux 已归档，需要替代方案
- **Alternatives Considered**:
  1. 使用 chi 库 — 活跃维护，API 类似 Gorilla Mux
  2. 使用 Go 1.22+ 标准库 ServeMux — 无第三方依赖，原生支持
- **Selected Approach**: 主推 Go 1.22+ 标准库 ServeMux，简要提及 chi 和 Gorilla Mux
- **Rationale**: 标准库方案无第三方依赖，符合 Go "标准库优先"的理念
- **Trade-offs**: 标准库功能相对简单，但对于课程足够
- **Follow-up**: 验证 Go 1.22+ ServeMux 的方法路由语法

## Risks & Mitigations
- **目录重编号风险** — 使用脚本批量重命名目录和更新内部引用
- **内容迁移风险** — 逐章迁移，保留原始内容作为备份
- **前置知识链断裂** — 生成章节依赖图，验证完整性
- **代码示例过时** — 逐一验证代码示例在最新 Go 版本下的可运行性

## References
- [Go 官方教程](https://go.dev/tour/) — Go 语言官方学习资源
- [Go 1.22 Release Notes](https://go.dev/doc/go1.22) — ServeMux 方法路由支持
- [chi 路由库](https://github.com/go-chi/chi) — Gorilla Mux 替代方案
- [Go 测试官方文档](https://go.dev/doc/tutorial/add-a-test) — testing 包使用指南
- [Go 泛型官方文档](https://go.dev/doc/tutorial/generics) — 泛型入门教程
