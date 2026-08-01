# 前端设计规范 · 总览（00）

> 本文档是 LearnLoop Web 前端的顶层设计文档，描述设计原则、信息架构、路由与目录结构。各专题详见对应文档。

## 文档索引

| 文档 | 主题 |
| --- | --- |
| [00-overview.md](./00-overview.md) | 设计原则、信息架构、路由与页面地图、目录结构（本文档） |
| [01-style.md](./01-style.md) | 设计令牌（色彩/字体/间距/阴影）、界面风格 |
| [02-layout.md](./02-layout.md) | 全局布局、响应式断点、导航 |
| [03-components.md](./03-components.md) | 共享组件清单与使用规范 |
| [04-interaction.md](./04-interaction.md) | 操作逻辑、反馈机制、键盘与移动端交互 |
| [05-pages.md](./05-pages.md) | 各页面结构与操作逻辑 |
| [06-process.md](./06-process.md) | 新增页面的接入流程（checklist） |

## 设计原则

1. **延续与系统化**：视觉延续既有的「米色纸张 + 硬边框硬阴影」语言，不做推倒重来；本次工作重点是将其系统化为可复用的设计令牌与组件，供新功能页面统一沿用。
2. **先做对，再做快**：信息架构与操作逻辑优先保证正确、自然；视觉装饰服从信息层级，不做无意义的点缀。
3. **默认可见**：关键状态（计时中、逾期、合格/不合格、待生效频率）必须在界面上直接可见，不依赖悬停或隐藏菜单。
4. **人话优先**：面向用户的文案避免技术术语（如「暂无数据」「Cron 表达式」→「今天没有待办的练习」「自定义时间」），解释操作与结果用自然语言。
5. **低压力学习场景**：练习相关交互减少挫败感（先完成再判定、失败可重练），但危险操作（删除）必须有明确确认。
6. **移动端可用**：所有页面在窄屏（<780px）下可用，练习会话在手机上可完整操作。

## 信息架构与路由

采用 **HashRouter**（Tauri 桌面壳 file:// 协议下刷新不 404，浏览器部署同样可用）。

```
#/                         首页看板
#/tasks/:taskId            任务工作区
#/practices/:id            练习详情
#/practice/:id/run         练习会话（全屏专注态）
#/settings                 设置
```

### 导航层级

- **一级导航（顶部固定）**：看板 / 任务 / 设置
- **二级导航**：任务工作区左侧任务列表；练习详情页内 Tabs（设置 / 历史）
- **不入导航**：练习详情、练习会话从任务工作区或看板待办进入；会话页为全屏专注态，无主导航

### 页面间跳转关系

```mermaid
graph LR
    A[看板] -->|点击待办| B[练习会话]
    A -->|点击动态/任务| C[任务工作区]
    C -->|点击练习| D[练习详情]
    D -->|开始练习| B
    D -->|补做/重做| B
    B -->|提交结果| D
    C -->|新建练习| D
```

## 目录结构

```
web/src/
  main.tsx              # HashRouter + 全局壳挂载
  App.tsx               # 路由表 + 全局壳（顶部导航 / RunningTimerBar / Toast 容器）
  api/                  # 接口封装（learning.ts 为既有模块，practice.ts 等按需新增）
  types/                # 共享类型定义（practice.ts、cron.ts 等）
  components/
    ui/                 # 通用基础组件（c- 前缀）：Button/Modal/ConfirmDialog/Toast/EmptyState/Tabs/Tag…
    practice/           # 练习领域组件：Timer/TableEditor/TableFiller/PdfViewer/CronBuilder/FrequencyPicker…
  pages/
    dashboard/          # 首页看板（p- 前缀）
    tasks/              # 任务工作区（既有 App.tsx 功能迁移至此）
    practice/           # 练习详情
    session/            # 练习会话（全屏专注态）
    settings/           # 设置
  hooks/                # 自定义 Hooks（useRunningTimer、useTaskQuery…）
  styles/
    tokens.css          # 设计令牌（CSS 变量）
    base.css            # reset、全局元素样式
    components.css      # 共享组件样式
    pages/              # 页面私有样式（dashboard.css、practice.css…）
  utils/                # 工具函数（时间格式化、cron 解析、宽松比对…）
```

### 迁移说明

既有 `App.tsx` 集中了任务/教材/笔记/打卡全部状态，规范落地时**按页面拆分迁移**：先拆出 `pages/tasks/`，其余页面随功能开发逐步迁入。迁移期间允许既有类名（`.task-*`、`.material-*`）暂存，新代码一律遵循 Q10 前缀约定。

## 技术选型约束

- React 18+ 函数组件 + Hooks，TypeScript strict，禁止 `any`
- 路由：`react-router-dom`（HashRouter）
- 样式：全局 CSS + CSS 变量，**不引入** CSS Modules / Tailwind / CSS-in-JS
- 状态：全局状态收敛到统一状态层（Context 或现有方案），避免散落
- 请求：统一走 `api/` 封装，禁止页面裸调 fetch
