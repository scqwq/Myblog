# Myblog 开发约定

## 修改范围

- 收到用户明确要求修改代码后，才改动代码。解释、分析、排查或方案讨论默认只读。文档按用户明确要求的范围更新。

## 当前进度与交接

- 数据库设计已完成。`blog-api` 定义账号、邮箱验证码和会话模型。`interaction-rpc` 定义评论模型并在连接 PostgreSQL 时执行迁移。`comments.user_id` 允许为空，以兼容旧匿名评论。
- 三份迁移按编号建评论表、建账号相关表、添加评论归属。数据库约束和迁移方式见 [docs/database.md](docs/database.md)。注册、登录、会话鉴权和登录后发表评论仍待实现。
- 数据库设计的 Go 改动已通过 `gofmt` 检查和 `go test ./...` 编译检查。当前仓库没有 Go 测试用例。
- 评论 RPC 默认连接 PostgreSQL，`COMMENT_RPC_USE_MEMORY=true` 可切换内存。已验证开关选择、无效值报错和命令行覆盖。执行环境拒绝了 PostgreSQL 的套接字连接，实库验收留在本机测试库中进行。验收时核对空库建表、旧库匿名评论保留，以及重启后跳过已应用的迁移。
- Hugo + Reimu 静态站已接入，包含首页、文章列表、详情、分类、标签和 404。`web/hugo/content/post/start-here.md` 是验收示例，旧博客内容后续按需迁移。配置、写文章和手动部署见 [docs/static-site.md](docs/static-site.md)。
- 已验证 Hugo Extended 0.161.1 构建、中文 URL、草稿清理，以及桌面和手机目录及外观偏好。Windows 和 Ubuntu 的 Nginx 配置均通过语法检查。验收环境无法发出本机回环 HTTP 请求，实际入口和反代待在本机终端复查。
- 下一阶段先接入账号与评论，自动发布和 Docker 留到最后，见 [TODO.md](TODO.md)。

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
| `web/public/`、`web/hugo/` | 分别放 Go 联调示例页和 Reimu 静态站。Hugo 生成目录为 `web/hugo/public/`。 |
| `deploy/nginx/myblog.conf`、`deploy/nginx/default.conf` | 分别供 Ubuntu 原生 Nginx 和现有 Compose 配置使用。 |
| `scripts/windows/` | Windows 整站启动和评论 RPC 启动脚本，使用本机工作区的 Hugo、Nginx 和 API 启动入口。 |
| `Dockerfile`、`compose.yaml` | 保留两个 Go 服务的镜像构建方案，部署时可与 Nginx、PostgreSQL 一起启动。 |

## 开发注意事项

- 示例页保持简洁，减少小字，去掉装饰性标签、重复说明和占位文案。
- 修改 HTTP 接口时，先改 `blog.api`，用 goctl 重新生成代码，并同步 `docs/openapi.yaml` 的参数、状态码和错误格式。
- 修改 RPC 时，先改 `interaction.proto` 再重新生成代码，保持已有字段编号稳定。生成命令见 README。
- Hugo 构建产物交给 Nginx 托管。评论接口按文章 slug 区分文章，沿用同一条路由。
- 密码和连接串通过环境变量传入。`.env` 留在运行环境中。

## 开发与测试要求

- 本地联调默认使用 Nginx、两项 Go 服务和 PostgreSQL。需要内存测试时，在 `.env` 设 `COMMENT_RPC_USE_MEMORY=true` 并重启 RPC，页面和 HTTP 调用仍经过 Nginx。Docker 打包留到部署阶段。
- 验证实库评论读写和重启后的持久化。改动代理规则时，用真实的 Nginx 验证转发。
- 提交 Go 改动前运行 `gofmt` 和 `go test ./...`。改动 Compose 配置时运行 `docker compose config --quiet`，验证首页、`GET /api/hello` 和评论读写。

## Windows 本地验收

- 先启动 PostgreSQL，再从工作区根目录 `D:\moresoftware\server\blog` 运行 `.\Myblog\scripts\windows\start-local.cmd`。本机也可以运行同目录下的 `.\start-local.cmd`。脚本构建 Hugo、启动 Nginx，并为评论 RPC 和 Go HTTP API 各开一个终端。`start-nginx.cmd`、`start-api.cmd` 和 `nginx-1.31.10/conf/myblog.conf` 位于 Myblog 仓库外。只查静态页面时，可单独构建并启动 Nginx。

  ```powershell
  .\scqwq.github.io\hugo.exe --source .\Myblog\web\hugo --minify --cleanDestinationDir --baseURL http://127.0.0.1:25959/
  .\start-nginx.cmd
  ```

- 从 [首页](http://127.0.0.1:25959/) 点进示例文章。验证 `/post/`、`/categories/`、`/tags/`、任意不存在的 URL，以及桌面右侧目录、手机顶部菜单和刷新后外观设置。
- `start-rpc.cmd` 读取 `.env` 中的 `COMMENT_RPC_USE_MEMORY`。默认值 `false` 使用 PostgreSQL。RPC 日志出现 `Using PostgreSQL for comments` 表示已完成连接检查和迁移。Windows Nginx 将 `/api/` 转发到 `127.0.0.1:8259`，对应 `.env` 的 `BLOG_API_PORT`。打开 [API 检查](http://127.0.0.1:25959/api/hello) 验证反代，再按 [README](README.md#验证评论接口) 在测试库里写入评论。只重启 RPC，随后再次查询同一条评论验证持久化。

## 更新记录

- 每个 commit 记录一条，写明日期、短哈希和具体改动。
- 收到明确指示后，可将多条记录合并，并保留对应的 commit 哈希。

- 2026-11-29 `f1c1748` 增加账号、邮箱验证码、会话及评论归属模型，接入 PostgreSQL 版本化迁移，补充数据库设计说明和开发计划。
- 2026-11-29 `a739b54` 接入 Hugo + Reimu 静态站、文章模板、阅读外观设置和 Ubuntu Nginx 配置，补充站点维护与手动发布说明。
- 2026-11-29 `c49db6b` 记录 Windows 静态站启动步骤与页面验收方式。
- 2026-11-30 `45289f7` 将 Windows 整站启动和 RPC 脚本纳入仓库，默认使用 Nginx 与 PostgreSQL，提供内存开关和评论持久化验收步骤。
