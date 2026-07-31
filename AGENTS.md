# AGENTS.md

本文档为 LearnLoop 项目的开发指导文档

## Git 提交规范

### 格式

```
<emoji> <type>(<scope>): <subject>

<body>

<footer>
```

- **emoji**：视觉分类标识，必须使用
- **type**：`feat` / `fix` / `refactor` / `docs` / `test` / `chore` / `style` / `perf`
- **scope**：可选，如 `(opds)`、`(spider)`、`(api)`、`(web)`
- **subject**：中文标题，概括变更内容，首字无需空格
- **body**：中文或中英文混排，每行为一个 `- ` 开头的条目，描述具体变更
- **footer**：可选的 `Refs:` 或 `BREAKING CHANGE:`

### Emoji 对照表

| Type       | Emoji | 含义                                    |
| ---------- | ----- | --------------------------------------- |
| `feat`     | ✨    | 新功能                                  |
| `fix`      | 🐛    | Bug 修复                                |
| `refactor` | ♻️    | 代码重构                                |
| `docs`     | 📚    | 文档变更                                |
| `test`     | 🧪    | 测试相关                                |
| `chore`    | 🔧    | 工程化/依赖/配置                        |
| `style`    | 🎨    | 代码格式/样式                           |
| `perf`     | ⚡    | 性能优化                                |
| `wip`      | 🚧    | 进行中（仅临时使用，合并前必须 squash） |

### 示例

```
✨ feat(opds): 实现 OPDS 基础层——可见性控制与 EPUB 制品生命周期

- DB: add opds_visible, content_updated_at, epub_compiled_at columns
- Repository: add OPDS CRUD methods
- OpdsCompilationService: new cron-based scheduler

Refs: ROADMAP OPDS 书源服务构建与分发
```

```
🐛 fix(api): 修复定时更新策略变更后调度器未正确重载的并发问题
```

```
📚 docs: 添加 OPDS 书源服务任务到路线图
```

### 约定

- 多条变更在同一提交中时，`subject` 概括主要变更，`body` 逐条列举
- 每行 body 以 `- ` 开头，长度不超过 72 字符（英文）或适当截断
- **禁止**仅重复文件列表而无语义描述的提交
- **禁止**在提交消息中包含内部指令或占位符（如 "TODO"、"TBD"）

## 项目框架

### 后端（Go）

- 语言版本：Go 1.22+，使用官方 `go.mod` 管理依赖，所有依赖锁定具体版本
- Web 框架：Gin（路由注册、中间件、参数绑定与校验）
- 数据访问：GORM（ORM）负责数据库读写，禁止在业务层手写裸 SQL（复杂查询除外）
- 目录结构：按职责分层，约定如下

  ```
  cmd/            # 可执行程序入口（main）
  internal/
    api/          # HTTP 处理器、路由、请求/响应 DTO
    service/      # 业务逻辑层
    repository/   # 数据访问层
    model/        # 数据模型（数据库实体）
  pkg/            # 可复用的公共包（如分页、鉴权、日志）
  ```

- 配置管理：通过环境变量 + 配置文件注入，禁止硬编码配置项
- 日志：使用结构化日志（如 slog），包含请求 ID 便于链路追踪

### 前端（TypeScript + React）

- 构建工具：Vite，`tsconfig` 开启 `strict` 模式
- 语言：TypeScript，禁止使用 `any` 绕过类型检查（确有需要须注释说明）
- 组件：React 18+ 函数组件 + Hooks，禁止使用 class 组件
- 状态管理：根据复杂度选择，全局状态收敛到统一的状态层，避免状态散落
- 样式：组件样式就近维护，避免无作用域全局 CSS 污染
- 请求：统一封装 HTTP 客户端（baseURL、拦截器、错误处理），页面禁止直接裸调 fetch
- 目录结构：按功能模块组织

  ```
  src/
    components/   # 通用组件
    pages/        # 页面级组件
    hooks/        # 自定义 Hooks
    api/          # 接口请求封装
    types/        # 共享类型定义
    utils/        # 工具函数
  ```

## 通用代码规范（前后端）

- 按功能与模块拆分代码，一个组件/函数只承担单一职责；可复用的组件、工具函数必须提取复用，禁止复制粘贴相同逻辑
- 单个文件行数不超过 1000 行；确需超长时必须拆分，仅在拆分确实不合理时允许超出，并在文件头部用注释说明原因

## 后端（Go）代码规范

- 统一使用 `gofmt` / `goimports` 格式化，提交前必须通过 `golangci-lint` 检查
- 命名：包名小写单词，不以下划线/连字符分隔；导出标识符使用 `CamelCase`；常量使用 `CamelCase`
- 错误处理：
  - 所有可能出错的调用必须显式处理错误，禁止用 `_` 静默吞掉错误
  - 错误必须向上传递并包装上下文（`fmt.Errorf("...: %w", err)`），禁止在底层直接打印后丢弃
  - 业务错误与系统错误区分：业务错误返回明确错误码给前端，系统错误记录日志
- 禁止使用 `panic` 处理可预期错误；`panic` 仅用于不可恢复的程序状态
- 使用 `context.Context` 贯穿请求链路，传播超时与取消信号，禁止滥用全局变量
- 并发：共享状态必须加锁或使用 channel 通信；注意 goroutine 生命周期，防止泄漏
- 资源管理：文件、数据库连接、HTTP 响应等必须 `defer` 关闭
- 响应格式统一：`{ code, message, data }`，错误信息对用户友好、不泄露内部细节

## 前端（TypeScript + React）代码规范

- 统一使用 ESLint + Prettier，提交前必须无 error；禁止禁用规则（`eslint-disable`）除非有充分理由
- 命名：
  - 组件使用 `PascalCase`（如 `BookCard.tsx`）
  - 函数/变量使用 `camelCase`
  - 常量使用 `UPPER_SNAKE_CASE`
  - 类型与接口使用 `PascalCase`，接口不加 `I` 前缀
- 组件职责单一：一个组件只做一件事，过长组件拆分为子组件
- 遵守 Hooks 规则：只在顶层调用 Hooks，不在条件/循环中调用；自定义 Hook 以 `use` 开头
- 依赖数组必须完整，避免因遗漏依赖产生过期闭包（stale closure）
- 禁止直接修改 props 与 state；更新状态使用不可变更新
- 清理副作用：事件监听、定时器、订阅必须在 `useEffect` 中正确清理
- 避免在渲染期间进行网络请求或昂贵计算，副作用统一放入 `useEffect` 或事件处理
- 关键用户操作增加 loading / 错误 / 空态三态处理，不出现无提示的白屏或卡死

## 开发注意事项

- 前后端接口以文档或类型共享方式对齐，接口变更需同步更新对端
- 涉及数据库变更必须提供迁移脚本，禁止直接改库
- 新增依赖需评估必要性与维护状态，避免引入冗余包
- 敏感信息（密钥、Token、连接串）一律走环境变量或密钥管理，禁止提交到仓库
- 提交前自查：格式化 → lint → 测试 → 构建，全部通过后再提交
- 代码评审关注点：正确性、并发安全、错误处理、性能、可维护性

## 代码测试与覆盖率要求

### 后端（Go）

- 测试框架：标准库 `testing` + `testify` 断言；数据库相关测试使用内存库或测试容器，不依赖开发环境
- 测试用例风格：优先表驱动测试（table-driven tests），覆盖正常、边界、异常输入
- 覆盖率要求：
  - `service`、`repository` 层覆盖率 ≥ 80%
  - `api` 层处理器至少覆盖成功路径与主要错误路径
  - 新代码覆盖率不得低于项目当前基线
- 提交前运行：`go test ./...`，新增功能必须附带对应测试

### 前端（TypeScript + React）

- 测试框架：Vitest + React Testing Library
- 覆盖范围：
  - 工具函数、状态逻辑必须单测，覆盖分支与边界
  - 组件测试覆盖关键交互与三态（loading / 错误 / 空态）渲染
  - 页面级联调以接口 Mock 为主，不依赖真实后端
- 覆盖率要求：核心模块覆盖率 ≥ 80%，新增代码不得降低整体覆盖率
- 提交前运行：`npm test` 与 `npm run build`，确保测试与构建均通过

### 通用约定

- 覆盖率报告纳入 CI 检查，低于阈值的提交不允许合并
- 修复 Bug 时先补充能复现问题的回归测试，再修改实现
