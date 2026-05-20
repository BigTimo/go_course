# Implementation Plan

- [ ] 1. 备份与目录结构准备
- [x] 1.1 备份原始课程内容
  - 将整个 go_course 目录复制为 go_course_backup
  - 验证备份完整性（所有 15 个章节目录和 README.md 存在）
  - _Requirements: 7.2_

- [x] 1.2 创建 17 章新目录结构
  - 按照设计文档创建新的 17 个章节目录（01-introduction 到 17-projects）
  - 新增目录：06-testing、10-generics
  - 验证目录编号连续，无跳跃
  - _Requirements: 7.1, 7.3_

- [ ] 2. 章节重编号与内容迁移
- [x] 2.1 重编号现有章节并迁移内容
  - 将原 06-data-structures 迁移至 07-data-structures
  - 将原 07-structs 迁移至 08-structs
  - 将原 08-interfaces 迁移至 09-interfaces
  - 将原 09-concurrency 迁移至 13-concurrency
  - 将原 10-error-handling 迁移至 12-error-handling
  - 将原 11-packages 迁移至 11-packages（编号不变）
  - 将原 12-file-operations 迁移至 14-file-operations
  - 将原 13-networking 迁移至 15-networking
  - 将原 14-database 迁移至 16-database
  - 将原 15-projects 迁移至 17-projects
  - 01-05 章保持不变
  - 验证所有 README.md 内容完整迁移，无丢失
  - _Requirements: 3.1, 3.2, 3.3, 3.4, 7.1, 7.2, 7.3_

- [x] 2.2 更新章节内部引用
  - 更新所有章节中"下一章"引用指向新编号
  - 更新所有章节中"上一章"引用指向新编号
  - 验证引用指向正确的章节
  - _Requirements: 7.1_

- [ ] 3. 新增章节创建
- [x] 3.1 (P) 创建测试基础章节（06-testing）
  - 创建 06-testing/README.md
  - 遵循统一章节模板（学习目标→前置知识→讲解→示例→练习→参考）
  - 覆盖 testing 包、表驱动测试、基准测试、测试覆盖率
  - 包含完整的 package main 代码示例
  - 包含 4 道练习题（难度递进）
  - 前置知识：第 05 章：函数
  - 验证章节内容完整且可运行
  - _Requirements: 2.1, 3.1, 6.1, 6.3_
  - _Boundary: 06-testing_

- [x] 3.2 (P) 创建泛型章节（10-generics）
  - 创建 10-generics/README.md
  - 遵循统一章节模板
  - 覆盖类型参数、类型约束、泛型函数和泛型类型
  - 包含完整的 package main 代码示例
  - 包含 4 道练习题（难度递进）
  - 前置知识：第 09 章：接口
  - 验证章节内容完整且可运行
  - _Requirements: 2.2, 3.2, 6.1, 6.3_
  - _Boundary: 10-generics_

- [ ] 4. 现有章节内容增强
- [x] 4.1 (P) 并发编程章节补充 Context 内容（13-concurrency）
  - 在 13-concurrency/README.md 中新增 Context 包章节
  - 覆盖 context.Background、context.WithCancel、context.WithTimeout、context.WithValue
  - 包含完整的 package main 代码示例
  - 更新学习目标，添加 Context 相关目标
  - 验证 Context 内容与现有并发内容衔接自然
  - _Requirements: 2.3, 6.1_
  - _Boundary: 13-concurrency_

- [x] 4.2 (P) 函数章节补充日志内容（05-functions）
  - 在 05-functions/README.md 中新增日志基础章节
  - 覆盖标准 log 包和 log/slog 结构化日志
  - 包含完整的 package main 代码示例
  - 更新学习目标，添加日志相关目标
  - 验证日志内容与函数章节主题契合
  - _Requirements: 2.4, 6.1_
  - _Boundary: 05-functions_

- [x] 4.3 (P) 网络编程章节更新第三方库（15-networking）
  - 将 Gorilla Mux 替换为 Go 1.22+ 标准库 ServeMux
  - 展示 ServeMux 的方法路由语法（GET /path、POST /path）
  - 保留对 Gorilla Mux 的简要提及，说明其历史地位和归档状态
  - 更新代码示例使用 ServeMux
  - 验证代码示例在 Go 1.22+ 下可运行
  - _Requirements: 5.1, 5.2, 5.3, 6.3_
  - _Boundary: 15-networking_

- [x] 4.4 (P) 综合项目章节更新项目示例（17-projects）
  - 将 Todo API 替换为任务管理系统（不同的项目示例）
  - 保留 Web 应用部分的结构，但使用新的业务场景
  - 更新代码示例
  - 验证新项目示例与第 15 章内容不重复
  - _Requirements: 1.3, 6.1_
  - _Boundary: 17-projects_

- [ ] 5. 内容去重
- [x] 5.1 去重基础语法与数据结构章节（03/07）
  - 精简 03-basic-syntax 中的 strconv 包内容，保留基础用法
  - 精简 03-basic-syntax 中的 strings 包内容，保留基础操作
  - 从 07-data-structures 中移除 strconv/strings 重复内容
  - 07-data-structures 仅保留切片、映射的高级用法
  - 验证去重后两章内容无重叠，知识边界清晰
  - _Requirements: 1.1, 1.4_

- [x] 5.2 去重环境搭建与包管理章节（02/11）
  - 保留 02-setup 中的 Go Modules 基础操作（go mod init、go get）
  - 从 11-packages 中移除 Go Modules 基础操作重复内容
  - 11-packages 专注高级模块概念（版本管理、replace 指令、私有模块）
  - 验证去重后两章内容无重叠
  - _Requirements: 1.2, 1.4_

- [ ] 6. 前置知识标注与模板统一
- [x] 6.1 为所有章节添加前置知识标注
  - 在每章 README.md 开头添加"## 前置知识"章节
  - 格式：`- 第XX章：{章节标题}（{简要说明}）`
  - 第 01 章前置知识为空
  - 验证前置知识引用的章节存在
  - 验证无循环依赖
  - _Requirements: 1.4, 4.1, 4.2, 4.3, 4.4, 6.1_

- [x] 6.2 统一章节内容模板
  - 确保每章遵循统一结构：学习目标→前置知识→知识点讲解→代码示例→练习题→参考资源
  - 学习目标控制在 3-5 个要点
  - 练习题保持 4 道，难度递进
  - 代码示例使用完整可运行的 package main 格式
  - 验证所有章节格式一致
  - _Requirements: 6.1, 6.2, 6.3, 6.4_

- [x] 6.3 消除超前引用
  - 第 01 章：为 goroutine/channel 预览内容添加"后续第 13 章详解"标注
  - 第 04 章：为 type switch 示例添加注释"interface{} 将在第 09 章详解"
  - 第 05 章：为 errors.New 添加"错误处理预览"标注
  - 验证所有超前引用已标注
  - _Requirements: 4.1, 4.2, 4.3, 4.4_

- [ ] 7. 验证与收尾
- [x] 7.1 验证课程结构完整性
  - 验证目录编号连续（01-17，无跳跃）
  - 验证每章 README.md 存在且非空
  - 验证前置知识引用有效（引用的章节存在）
  - 验证无循环依赖
  - 生成章节依赖图，确认依赖关系正确
  - _Requirements: 7.1, 7.2, 7.3_

- [x] 7.2 验证内容质量
  - 验证所有章节遵循统一模板
  - 验证前置知识标注准确
  - 验证代码示例在 Go 1.22+ 下可运行
  - 验证重复内容已消除
  - 验证新增章节（06-testing、10-generics）内容完整
  - _Requirements: 6.1, 6.2, 6.3, 6.4_

- [x] 7.3 更新 steering 文件
  - 更新 .kiro/steering/structure.md 的章节划分描述
  - 更新章节编号映射（01-17）
  - 验证 steering 文件与实际课程结构一致
  - _Requirements: 7.1_
