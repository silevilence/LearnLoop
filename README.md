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

## 配置优先级

默认值 < `config.yaml` < `LEARNLOOP_*` 环境变量。支持的主要变量见
`.env.example`；配置文件完整字段见 `config.example.yaml`。
