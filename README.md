# Myblog

用 go-zero 搭建的博客后端骨架。浏览器通过 HTTP 调用 `blog-api`，评论请求通过 gRPC 交给 `interaction-rpc`。本地可以用 Go 直接提供示例页，并在内存里保存评论。部署时由 Nginx 提供静态页面，评论由 PostgreSQL 持久化。

## 本地启动（只用 Go）

安装 Go 1.25 或更新版本。两个服务从项目根目录启动时自动读取 `.env`。新环境可把 `.env.example` 复制为 `.env`。Mock 模式下可留空数据库密码。从项目根目录打开两个 PowerShell 终端，分别运行：

```powershell
# 终端一：启动评论 RPC，使用内存仓储
go run ./services/interaction-rpc -f ./services/interaction-rpc/etc/blog.comments.v1.yaml -memory
```

```powershell
# 终端二：启动 HTTP API，并直接托管示例首页
go run ./services/blog-api -f ./services/blog-api/etc/blog-api.yaml -web ./web/public/index.html
```

打开 [http://127.0.0.1:8080/](http://127.0.0.1:8080/)。`blog-api` 直接返回首页，页面里的 `fetch('/api/hello')` 走同一个端口。下面的评论接口测试也适用于这种启动方式。内存仓储实现了和 PostgreSQL 仓储相同的 `CommentRepository` 接口，评论依然经过真实的 gRPC 调用。重启评论 RPC 后，测试评论会清空。

需要联调真实数据库时，填写 `.env` 的数据库配置并去掉 `-memory`。各终端用 Ctrl+C 停止对应服务。

## 环境配置

| 变量 | 用途 |
| --- | --- |
| `BLOG_API_HOST`、`BLOG_API_PORT` | 本机 Go HTTP 监听地址和端口，默认 `127.0.0.1:8080`。 |
| `COMMENT_RPC_PORT` | 同时设置本机 RPC 监听端口和 HTTP 服务的 RPC 目标端口，默认 `9000`。已有的 `COMMENT_RPC_LISTEN` 和 `COMMENT_RPC_ENDPOINT` 可分别覆盖完整地址。 |
| `POSTGRES_DSN` | 本机 Go 的可选 PostgreSQL 连接串。显式写入 DSN 的字段优先。 |
| `PGHOST`、`PGPORT`、`PGDATABASE`、`PGUSER`、`PGSSLMODE`、`POSTGRES_PASSWORD` | PostgreSQL 的连接字段。可留空 DSN，只填这些字段。 |
| `BLOG_BIND_ADDRESS`、`BLOG_HTTP_PORT`、`BLOG_WEB_DIR` | Compose 的 Nginx 入口地址、主机端口和静态目录。入口默认 `127.0.0.1:8081`。 |

终端中已设置的环境变量优先于 Go 读取的 `.env`。修改 `.env` 后重启对应服务。Compose 内部通过服务名连接数据库，使用 `PGPORT`、`PGDATABASE`、`PGUSER` 和 `POSTGRES_PASSWORD`。本机的 `POSTGRES_DSN` 和 `PGHOST` 供直接运行 Go 使用。

若用 Windows 版 Nginx 手动联调，`BLOG_HTTP_PORT` 只对 Compose 生效。Windows 的 Nginx 监听地址和 `proxy_pass` 在它自己的配置中设置，转发目标应对应 `BLOG_API_PORT`。

## 目录

| 位置 | 职责 |
| --- | --- |
| `services/blog-api/blog.api` | goctl 使用的 HTTP 路由和类型定义 |
| `services/blog-api/internal/handler` | HTTP 参数解析、响应和错误码 |
| `services/blog-api/internal/logic` | Hello World 和评论 RPC 调用 |
| `services/interaction-rpc/interaction.proto` | gRPC 服务和消息定义 |
| `services/interaction-rpc/internal/logic` | 评论校验和查询、创建流程 |
| `services/interaction-rpc/internal/model` | `Comment` 模型和 `CommentRepository` 接口 |
| `services/interaction-rpc/internal/repository` | PostgreSQL 连接、迁移和 GORM 实现，以及本地测试用的内存实现 |
| `docs/openapi.yaml` | 对外的 OpenAPI 3.1 HTTP 契约 |
| [数据库设计](docs/database.md) | 账号、验证码、会话和评论模型及 PostgreSQL 迁移 |
| `web/public/index.html` | 由 Go 本地托管或由 Nginx 部署的示例页面 |
| `web/hugo/content/post` 和 `web/hugo/static` | 预留给现有博客的 Markdown 和静态资源 |
| `deploy/nginx` 和 `compose.yaml` | Nginx 路由、镜像构建、服务网络和数据库数据卷 |

## 部署阶段用 Docker Compose 运行

需要 Docker Engine 或 Docker Desktop，以及 Compose。进入本项目根目录，把 `.env.example` 复制为 `.env`，给 `POSTGRES_PASSWORD` 设置一个密码。Windows PowerShell 可以用 `Copy-Item .env.example .env`，Ubuntu 可以用 `cp .env.example .env`。

```sh
docker compose up -d --build
docker compose ps
```

在浏览器打开 [http://127.0.0.1:8081/](http://127.0.0.1:8081/)。页面标题由 HTML 提供，下面的「Go API 返回：Hello World」由页面的 `fetch('/api/hello')` 加载。可以在浏览器开发者工具的 Network 面板看到这两个请求。

| 请求 | 实际路径 |
| --- | --- |
| `GET /` | 浏览器 → Nginx → `web/public/index.html` |
| `GET /api/hello` | 浏览器 → Nginx → `blog-api` |
| 评论接口 | 浏览器 → Nginx → `blog-api` → gRPC → `interaction-rpc` → PostgreSQL |

如果入口端口被占用，在 `.env` 中修改 `BLOG_HTTP_PORT`。Compose 默认把网站绑定到服务器本机。部署到 Ubuntu 后，可以用 SSH 端口转发先验证，也可以通过 `BLOG_BIND_ADDRESS` 和 `BLOG_HTTP_PORT` 配置对外入口。Ubuntu 上若当前用户需要管理员权限才能访问 Docker，请在命令前加 `sudo`。

服务在后台运行，关掉终端后继续运行。用 `docker compose stop blog-api` 和 `docker compose start blog-api` 停启单个服务。四个服务都使用 `unless-stopped`。PostgreSQL 数据保存在 `postgres-data` 数据卷中。

## 验证评论接口

在 PowerShell 执行下面的命令。第一次调用创建测试评论，第二次读取同一篇文章的评论。使用 Compose 时，把地址换成 Nginx 的入口。

```powershell
$url = 'http://127.0.0.1:8080/api/posts/hello-world/comments'
$body = @{ author = 'Reader'; body = 'Hello from Myblog' } | ConvertTo-Json -Compress
Invoke-RestMethod -Method Post -Uri $url -ContentType 'application/json' -Body $body
Invoke-RestMethod -Method Get -Uri $url
```

POST 成功返回 `201`，GET 返回该 slug 最近的 50 条评论。使用 PostgreSQL 时，RPC 启动会创建评论表和索引。当前骨架按 slug 存取评论，暂时允许匿名提交，也未连接文章清单来检查 slug 是否存在。

## 直接运行 Go 服务并连接本机 PostgreSQL

先启动本机 PostgreSQL，在 `.env` 填写已存在的数据库、用户和密码，或填写 `POSTGRES_DSN`。然后从项目根目录在两个终端运行。

```powershell
# 终端一。加载 .env 并启动使用 PostgreSQL 的评论服务。
go run ./services/interaction-rpc -f ./services/interaction-rpc/etc/blog.comments.v1.yaml

# 终端二。用 Go 同时提供本地示例页和 HTTP API。
go run ./services/blog-api -f ./services/blog-api/etc/blog-api.yaml -web ./web/public/index.html
```

## 修改接口与迁移 Hugo

在项目根目录运行以下 PowerShell 命令。生成 RPC 需要 `protoc`、`protoc-gen-go` 和 `protoc-gen-go-grpc`。当前骨架使用 goctl 1.10.2 生成。

```powershell
Push-Location services/blog-api
goctl api go -api blog.api -dir .
Pop-Location

Push-Location services/interaction-rpc
goctl rpc protoc interaction.proto --go_out=. --go-grpc_out=. --zrpc_out=.
Pop-Location

go test ./...
```

迁移旧博客时，将 `content/post` 和 `static` 按原目录结构放进 `web/hugo`，再搬入 Hugo 配置和主题。构建完成后把 `BLOG_WEB_DIR` 指向 Hugo 的产物目录。文章仍由 Hugo 生成网址，评论始终走同一个 `/api/posts/{slug}/comments`。评论 slug 采用小写英文字母、数字和连字符，接入正文模板时可给文章指定一个稳定的标识。迁移文章与服务器发布 workflow 留待后续接入。
