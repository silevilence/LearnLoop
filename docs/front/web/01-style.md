# 前端设计规范 · 界面风格（01）

> 定义 LearnLoop 的视觉语言：设计令牌（色彩/字体/间距/阴影/圆角）与通用界面风格。新页面必须从令牌取值，禁止硬编码色值/字号/间距。

## 设计语言概述

「**纸张上的学习桌**」——米色纸张底色、细网格辅助线、硬边框 + 硬阴影（粗野主义点缀）、衬线大标题 + 等宽小字的对比。整体给人安静、专注、有手作质感的学习氛围。

三条铁律：

1. 所有取值来自 CSS 变量（令牌），禁止硬编码
2. 新页面沿用既有视觉语言，不做风格创新（除非本规范另行更新）
3. 装饰性元素（网格、硬阴影）服务于分区与层级，不喧宾夺主

## 设计令牌（tokens.css）

以下为规范令牌与当前实现值的对照。实现时以 `tokens.css` 为准，此处为设计意图说明。

### 色彩

| 令牌 | 值 | 用途 |
| --- | --- | --- |
| `--color-bg` | `#e9e4d8` | 页面底色（米色纸张） |
| `--color-bg-grid` | `rgba(55,52,42,.042)` | 网格线色 |
| `--color-surface` | `#fffdf4` | 卡片/输入/编辑器表面 |
| `--color-surface-2` | `#f8f5ea` | 次级表面（弹窗、note-studio） |
| `--color-surface-3` | `#e8e5d8` | 次级表面（工具栏、标签底） |
| `--color-ink` | `#22251f` | 主文字（深墨绿黑） |
| `--color-ink-2` | `#62665c` | 次级文字（说明、小字） |
| `--color-ink-3` | `#73796c` | 弱化文字（时间戳、角标） |
| `--color-line` | `#aaa99c` | 边框（输入、卡片） |
| `--color-line-strong` | `#282b24` | 强边框（masthead 下划线、主按钮） |
| `--color-accent` | `#e65e40` | 强调色（橙红）：选中态、重点数据、链接 hover |
| `--color-primary` | `#252820` | 主按钮底色、选中 tab |
| `--color-success` | `#647d5d` | 成功/合格/打卡状态（沿用 status-dot 绿） |
| `--color-danger` | `#a43728` | 危险操作、错误、逾期 |
| `--color-danger-bg` | `#fff0db` | 错误横幅/提示背景 |
| `--color-checkin` | `#697861` | 打卡按钮底色 |

**语义约定**：新功能新增状态色（如「进行中」蓝、「已忽略」灰）须先在本文档登记语义与取值，避免各自取色。

### 字体

| 令牌 | 值 | 用途 |
| --- | --- | --- |
| `--font-display` | `'Noto Serif SC', 'Microsoft YaHei', serif` | 大标题、区块标题（衬线） |
| `--font-body` | `'DM Mono', 'Microsoft YaHei', monospace` | 正文、表单、等宽小字 |
| `--font-size-xs` | `.61rem` | 时间戳、角标、辅助说明 |
| `--font-size-sm` | `.7rem ~ .78rem` | 正文小字、按钮 |
| `--font-size-md` | `.95rem` | 列表主文字 |
| `--font-size-lg` | `1.3rem ~ 1.8rem` | 区块标题 |
| `--font-size-display` | `clamp(2rem, 4.6vw, 4.4rem)` | 页面大标题（仅看板） |

**使用约定**：
- 标题一律衬线（Noto Serif SC），正文/数据一律等宽（DM Mono）
- 数字与时间显示用等宽字体（计时器、日期戳），保证跳动时宽度稳定

### 间距与尺寸

- 间距梯度：`4 / 8 / 12 / 18 / 24 / 30 / 40`（px），实现为 `--space-1` ~ `--space-7`
- 页面留白：`padding: 30px clamp(18px, 4vw, 64px) 64px`
- 卡片内边距：`18px ~ 25px`
- 内容区最大宽度：`min(1500px, 100%)`

### 阴影（硬阴影，无模糊）

| 令牌 | 值 | 用途 |
| --- | --- | --- |
| `--shadow-sm` | `3px 3px 0 rgba(54,57,48,.11)` | 卡片 |
| `--shadow-md` | `7px 7px 0 rgba(39,42,34,.15)` | 主布局容器（learning-layout） |
| `--shadow-lg` | `10px 10px 0 rgba(29,32,26,.3)` | 弹窗 |

**规则**：阴影一律无模糊、无圆角偏移的硬阴影；hover 时按钮阴影增大 2px 并位移 `-1px,-1px`（现有 primary-button 行为，作为通用 hover 动效规范）。

### 圆角

**全局不设圆角（`border-radius: 0`）**，这是粗野主义语言的一部分。输入框、按钮、卡片、弹窗均为直角。

### 边框

- 常规元素：`1px solid var(--color-line)`
- 强调分隔（masthead 底）：`3px solid var(--color-line-strong)`
- 选中态（任务行）：`border-left: 4px solid var(--color-accent)`

## 网格背景

页面底色叠加细网格辅助线：

```css
background-color: var(--color-bg);
background-image:
  linear-gradient(var(--color-bg-grid) 1px, transparent 1px),
  linear-gradient(90deg, var(--color-bg-grid) 1px, transparent 1px);
background-size: 28px 28px;
```

仅页面级容器使用网格背景；卡片、弹窗等表面元素使用纯色，不与网格叠加。

## 通用元素样式

### 按钮（详见 03-components 的 Button）

| 形态 | 底色 | 文字 | 边框 |
| --- | --- | --- | --- |
| primary | `--color-primary` | `#fffdf4` | `--color-line-strong` + 硬阴影 |
| secondary | `#f7f4e9` | `--color-ink` | `--color-line` |
| danger | `#fff5eb` | `--color-danger` | `#c54d37` |
| ghost（新增） | transparent | `--color-ink-2` | 无 |

字号统一 `--font-size-sm`，内边距 `10px 14px`；禁用态 `opacity .48 + not-allowed`。

### 输入控件

- 边框 `1px solid var(--color-line)`，直角，背景 `--color-surface`
- 聚焦 outline 用 `--color-accent`
- textarea `resize: vertical`

### 表单标签

- 字号 `--font-size-sm`，颜色 `--color-ink-2`，与输入框间距 `6px`
- 表单内 label 以 grid 包裹输入框（现有 modal 模式）

## 新状态色登记（本次扩展）

| 语义 | 取值建议 | 用途 |
| --- | --- | --- |
| 逾期 | `--color-danger` | 待办逾期标记 |
| 固定格（表头） | 表面 `--color-surface-3` + 角标 | 填表练习「固定显示」格子 |
| 合格 | `--color-success` | 结果徽章 |
| 不合格 | `--color-danger` | 结果徽章 |
| 计时中 | `--color-accent` | RunningTimerBar、会话页计时 |

## 深色模式预留

本期不实现深色模式，但**所有颜色必须走 CSS 变量**，禁止任何硬编码色值出现在组件样式/内联样式中。未来以 `[data-theme="dark"]` 覆盖令牌即可启用。

## 图标与装饰

- 图标优先使用 Unicode 字符/文本符号（现有 `✕`、`✓`、`⏱` 等），不引入图标库
- 如需图形化图标（PDF 缩略图、空态插图），用简单几何 CSS/内联 SVG，风格与现有粗线条一致
