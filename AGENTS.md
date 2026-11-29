# Myblog 开发约定

## 修改范围

- 收到用户明确要求修改代码后，才改动代码。解释、分析、排查或方案讨论默认只读。文档按用户明确要求的范围更新。

## 当前进度与交接

- 数据库设计已完成。`blog-api` 定义账号、邮箱验证码和会话模型。`interaction-rpc` 定义评论模型并在连接 PostgreSQL 时执行迁移。`comments.user_id` 允许为空，以兼容旧匿名评论。
- 三份迁移按编号建评论表、建账号相关表、添加评论归属。数据库约束和迁移方式见 [docs/database.md](docs/database.md)。注册、登录、会话鉴权和登录后发表评论仍待实现。
- 数据库设计的 Go 改动已通过 `gofmt` 检查和 `go test ./...` 编译检查。当前仓库没有 Go 测试用例。
- 本阶段以完成设计为目标，PostgreSQL 实库验收暂缓。恢复验收时，用独立测试库验证空库建表、旧库升级后保留匿名评论、重复启动跳过已应用的迁移。
- 后续开发顺序见 [TODO.md](TODO.md)。当前计划先迁移 Hugo 内容和自动发布，再接入账号与评论功能。

## 目录职责

| 路径 | 用途 |
| --- | --- |
| `services/blog-api/` | HTTP 入口。`internal/handler` 解析请求、返回响应，`internal/logic` 处理业务或调用评论 RPC。 |
| `services/interaction-rpc/` | 评论 gRPC 服务。`internal/logic` 处理评论业务，`internal/model` 定义模型和仓储接口，`internal/repository` 提供 PostgreSQL 和内存实现。 |
| `services/blog-api/internal/model/` | 账号、邮箱验证码和会话模型。 |
| `services/internal/database/` | PostgreSQL 迁移入口和按版本编号维护的 SQL。 |
| `services/blog-api/blog.api`、`docs/openapi.yaml` | 分别是 goctl 的 HTTP 路由定义和对外的 HTTP 接口文档。 |
| `services/interaction-rpc/interaction.proto` | 评论 gRPC 接口和消息定义。 |
| 两个服务各自的 `etc/*.yaml` | 配置监听地址、超时，HTTP 服务另配置 RPC 连接地址。 |
| `web/public/`、`web/hugo/` | 分别放示例页和待迁移的 Hugo 文章与静态资源。 |
| `deploy/nginx/default.conf` | 配置静态文件托管和 `/api/` 转发。 |
| `Dockerfile`、`compose.yaml` | 保留两个 Go 服务的镜像构建方案，部署时可与 Nginx、PostgreSQL 一起启动。 |

## 开发注意事项

- 示例页保持简洁，减少小字，去掉装饰性标签、重复说明和占位文案。
- 修改 HTTP 接口时，先改 `blog.api`，用 goctl 重新生成代码，并同步 `docs/openapi.yaml` 的参数、状态码和错误格式。
- 修改 RPC 时，先改 `interaction.proto` 再重新生成代码，保持已有字段编号稳定。生成命令见 README。
- Hugo 构建产物交给 Nginx 托管。评论接口按文章 slug 区分文章，沿用同一条路由。
- 密码和连接串通过环境变量传入。`.env` 留在运行环境中。

## 开发与测试要求

- 本地使用纯 Go，按 **Go 开发 → Mock 测试 → 真实测试 → 部署到服务器** 推进。Docker 打包留到部署阶段。
- Mock 测试用 `blog-api -web` 提供示例页，用 `interaction-rpc -memory` 保存评论，保留真实的 HTTP 和 gRPC 调用。
- 真实测试接入 PostgreSQL，验证评论读写和持久化。改动代理规则时，用真实的 Nginx 验证转发。
- 提交 Go 改动前运行 `gofmt` 和 `go test ./...`。改动 Compose 配置时运行 `docker compose config --quiet`，验证首页、`GET /api/hello` 和评论读写。

## 更新记录

- 每个 commit 记录一条，写明日期、短哈希和具体改动。
- 收到明确指示后，可将多条记录合并，并保留对应的 commit 哈希。

- 2026-11-29 `f1c1748` 增加账号、邮箱验证码、会话及评论归属模型，接入 PostgreSQL 版本化迁移，补充数据库设计说明和开发计划。
