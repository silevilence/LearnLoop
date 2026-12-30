# LearnLoop

个人学习任务、教材笔记与练习管理工具。当前仓库包含可运行的 Go + React 基础架构。

## 本地开发

需要 Go 1.26+ 与 Node.js 24+。首次运行安装依赖：

```sh
go mod download
npm install
npm --prefix web install
```

可选：复制 `config.example.yaml` 为 `config.yaml`，或通过 `.env.example` 中的
`LEARNLOOP_*` 环境变量覆盖配置。默认使用 SQLite，数据库与上传文件位于 `data/`。

```sh
npm run dev
```

该命令同时启动 API（`http://localhost:8080`）与 Vite（`http://localhost:5173`）。
Vite 会将 `/api` 请求代理至后端；后端也会为 Vite 地址返回 CORS 响应头。

```sh
go test ./...
npm --prefix web test -- --run
npm run build
```

## Docker 发布

```sh
docker compose up --build
```

镜像是单一运行容器：Go 提供已构建的前端静态资源，`learnloop-data` 卷持久化
SQLite 数据库与上传文件。访问 `http://localhost:8080`。

## 自动发布

发布前，在根目录的 [changelog.md](changelog.md) 顶部、`# Change Log` 下方写入新版本。
例如首次发布 `1.2.3` 时，文件内容可以是：

```markdown
# Change Log

## V1.2.3

### ✨ 新功能

- 可以为学习任务添加教材和笔记。
```

后续版本按需添加 `### 🚀 优化` 和 `### 🐛 Bug 修复`，省略空分类。可用以下命令
在仓库根目录预览正文（Bash）。脚本只读取对应二级标题下的内容，直到下一个二级标题。
版本缺失、重复或正文为空都会中止发布。

```sh
node .github/scripts/release-notes.mjs v1.2.3 < changelog.md
```

将更新日志和版本变更一起提交，再将指向该提交的 `v1.2.3` 或 `V1.2.3` 标签推送到 GitHub。
每次只推送一个版本标签。仓库需允许 GitHub Actions 的 `GITHUB_TOKEN` 写入
Contents 和 Packages。[发布工作流](.github/workflows/release.yml) 会构建一次镜像，随后：

- 将同一镜像推送到 `ghcr.io/silevilence/learnloop:1.2.3` 和 `ghcr.io/silevilence/learnloop:latest`。
- 创建 GitHub Release，附上 `learnloop-1.2.3-linux-amd64.tar.gz`。解压到空目录，
  在该目录执行 `./learnloop` 即可启动，保留同级的 `web/dist`。

预发布标签（如 `v1.2.3-rc.1`）会创建 GitHub 预发布版，也会更新镜像的 `latest`。
版本含构建信息时，镜像标签把 `+` 替换为 `_`，例如 `1.2.3+build.5` 对应 `1.2.3_build.5`。

## 配置优先级

默认值 < `config.yaml` < `LEARNLOOP_*` 环境变量。支持的主要变量见
`.env.example`；配置文件完整字段见 `config.example.yaml`。

## 互动学习

打开任务，点击「互动学习与错题复习」。选课后可动手实验或直接做题，正式提交自动打卡。服务端按本地自然日安排复测。旧任务不自动选课，原有填表和 PDF 练习独立保留。

首次升级前停服并备份 SQLite 数据库与上传目录。启动时自动执行增量迁移，重复启动不会重置课程。要暂时关闭入口和相关接口，在配置文件顶层写 `study_enabled: false` 或设置环境变量 `LEARNLOOP_STUDY_ENABLED=false` 后重启。重新开启后可继续原答卷。关闭期间删除任务仍会一并删除该任务的学习记录。

### 自建课与导入

普通任务进入互动学习后可直接自建课程。每节课对应一个考点，暖身实验可选，正式题用独立题干。内置课程也可增补个人单选题。在「导入题库」展开编号与格式说明，复制当前任务的课程编号。文件使用 UTF-8 JSON，一次 1–100 题，文件上限 2 MB。下面是一个最大流考点的例子。

```json
[
  {
    "lesson": "flow",
    "prompt": "两条路每分钟合计可送来 8 箱，唯一出口每分钟只能通过 5 箱。最多能送出多少箱？",
    "options": ["5", "8"],
    "answer": 0,
    "source": "自编配送题",
    "hint": "看汇合点后的限制。",
    "explanation": "出口最多送出 5 箱，支路供应充足。",
    "location": "lab"
  }
]
```

`answer` 从 0 开始，`location` 可以是 `body`（正文）、`lab`（有实验）或 `image`（有插图）。预览会标出缺项、同考点重复题干和无效引用。确认时只添加合格题，不改旧答卷。只有一道题的考点补齐不同题后可恢复复测。

### 可选的 AI 编写助手

默认关闭。不配置时，手工创建、练习、复测和导入均可用。需要时，在服务端设置环境变量 `LEARNLOOP_AI_ENDPOINT`（兼容 Chat Completions 的完整 POST 地址）、`LEARNLOOP_AI_MODEL` 和按需使用的 `LEARNLOOP_AI_TOKEN`。远程地址使用 HTTPS，回环地址可使用 HTTP。密钥只从服务端环境变量读取。此功能会使用服务端配置的模型额度，请只在可信访问范围内开放。

在自建课程里展开 AI 编写，选取笔记或粘贴摘录，核对目标主机与将要发送的内容。仅在点击生成后请求模型。接口需返回 `choices[0].message.content`，内容为结构化课程 JSON。生成的内容可填入编辑器或只追加变式。生成时不入库，发布需本人核对，模型不可替你确认。
