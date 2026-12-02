# Myblog 运行与维护

## 服务器 Docker Compose 部署

适用于 Linux amd64 服务器和带 `up --wait` 的 Docker Compose v2。在同一个部署目录放置仓库中的 `compose.production.yaml`、`.env.production.example` 和 `blogctl` 即可。生产配置单独使用。它从 GHCR 拉取网页和两个 Go 镜像，并运行 PostgreSQL 17。

### 首次准备

在服务器的部署目录执行以下命令。头像目录由 API 容器内的用户 65532 写入。

```sh
umask 077
cp -n .env.production.example .env.production
sudo install -d -o 65532 -g 65532 -m 0700 var/avatars
```

编辑 `.env.production`，填写以下值。数据库密码用于首次初始化，数据库和共享密钥在后续更新中继续沿用。

| 变量 | 填写内容 |
| --- | --- |
| `WEB_IMAGE_TAG`、`BACKEND_IMAGE_TAG` | 分别核对 GHCR 网页包和两个后端包的完整提交号。模板预填了首次发布提交。后续仅更新有新版本的一组。 |
| `POSTGRES_PASSWORD` | 在服务器运行 `openssl rand -hex 32`，填入生成的数据库密码。 |
| `BLOG_AUTH_SECRET` | 另运行 `openssl rand -base64 32`，填入完整输出，API 和 RPC 共用。 |
| `BLOG_SMTP_EMAIL`、`BLOG_SMTP_PASSWORD` | QQ 发件邮箱完整地址及其 SMTP 授权码。 |
| `BLOG_HTTP_PORT`、`BLOG_BIND_ADDRESS` | 默认通过公网 IP 的 8081 端口提供 HTTP。在云安全组和主机防火墙允许该 TCP 端口。 |
| `BLOG_COOKIE_SECURE` | HTTP 用 `false`，接入 HTTPS 后改为 `true`。 |

网页的正式访问地址在构建时确定。GitHub 仓库的 **Settings → Secrets and variables → Actions → Variables** 中，将 `SITE_BASE_URL` 设为 `http://实际公网IP:8081/`。如果镜像使用了默认 localhost 地址，设置后手动重新运行“发布网页镜像”，并核对网页标签。

私有 GHCR 包需要先执行 `docker login ghcr.io -u 你的GitHub用户名`，在密码提示处输入有包读取权限的 classic PAT（`read:packages`）。公开包可以直接拉取。

### 启停与更新

```sh
sh blogctl pull
sh blogctl start
sh blogctl status
```

启动时确认一次，脚本会等待首页和评论读取接口就绪。打开 `http://实际公网IP:8081/`，并验证注册邮件、登录、头像和评论。断开 SSH 后容器继续运行。执行 `sh blogctl stop` 并确认可停止整站，数据库卷和头像目录保留。启用 Docker 系统服务开机启动后，运行中的博客可随主机重启恢复。

手动更新时先修改对应镜像标签，再运行 `sh blogctl pull` 和 `sh blogctl start`。停站期间可单独拉取镜像，待需要开站时再启动。备份时保存 PostgreSQL 数据库、`var/avatars/` 和服务器的 `.env.production`。用 `docker compose --env-file .env.production -f compose.production.yaml logs --tail=80` 查看启动日志。

Myblog 使用 Hugo 和 Reimu 生成博客页面。Nginx 提供页面并将 `/api/` 请求转发给 `blog-api`。账号、会话和评论默认保存到 PostgreSQL，评论业务由 `interaction-rpc` 处理。

正式博客页面位于 `web/hugo/`，由 Hugo Extended 和 Reimu 构建。站点配置、新建文章、Windows 预览和 Ubuntu 手动发布见 [静态站点维护](static-site.md)。

## Windows 本地联调

安装 Go 1.25 或更新版本。Go 服务从 Myblog 项目根目录启动时读取 `.env`。新环境可由 `.env.example` 创建 `.env`，填入已存在的 PostgreSQL 数据库和账号，或填写 `POSTGRES_DSN`。本机 Windows Nginx 配置要求 `BLOG_API_PORT=8259`。

先启动本机 PostgreSQL，再从工作区根目录 `D:\moresoftware\server\blog` 运行 `.\Myblog\scripts\windows\start-local.cmd`。本机也可以运行原有入口 `.\start-local.cmd`。脚本使用同级参考仓库的 Hugo 和工作区的 `start-nginx.cmd`、`start-api.cmd`，构建页面、启动 Nginx，并为 RPC 和 HTTP API 分别打开终端。Nginx 已启动时，可单独用 `start-rpc.cmd` 和 `start-api.cmd` 启动或重启 Go 服务。

打开 [首页](http://127.0.0.1:25959/) 和 [API 检查](http://127.0.0.1:25959/api/hello)。若需要短期使用内存保存评论，把 `COMMENT_RPC_USE_MEMORY` 改为 `true` 后重启 RPC。此时页面和接口仍经过 Nginx，评论在 RPC 重启后清空。各 Go 服务用 Ctrl+C 停止，Nginx 用 `stop-nginx.cmd` 停止。

## 环境配置

| 变量 | 用途 |
| --- | --- |
| `BLOG_API_HOST`、`BLOG_API_PORT` | 本机 Go HTTP 监听地址和端口，默认 `127.0.0.1:8080`。 |
| `COMMENT_RPC_PORT` | 同时设置本机 RPC 监听端口和 HTTP 服务的 RPC 目标端口，默认 `9000`。已有的 `COMMENT_RPC_LISTEN` 和 `COMMENT_RPC_ENDPOINT` 可分别覆盖完整地址。 |
| `COMMENT_RPC_USE_MEMORY` | `false`（默认）使用 PostgreSQL，`true` 使用内存。显式传入 `-memory` 或 `-memory=false` 时，命令行覆盖该值。 |
| `POSTGRES_DSN` | 本机 Go 的可选 PostgreSQL 连接串。显式写入 DSN 的字段优先。 |
| `PGHOST`、`PGPORT`、`PGDATABASE`、`PGUSER`、`PGSSLMODE`、`POSTGRES_PASSWORD` | PostgreSQL 的连接字段。可留空 DSN，只填这些字段。 |
| `BLOG_AUTH_SECRET` | Base64 编码的至少 32 个随机字节。API 和评论 RPC 使用同一个值。 |
| `BLOG_SMTP_EMAIL`、`BLOG_SMTP_PASSWORD` | QQ 发件邮箱完整地址和 SMTP 授权码。 |
| `BLOG_SMTP_HOST`、`BLOG_SMTP_PORT` | SMTP 隐式 TLS 地址，默认 `smtp.qq.com:465`。 |
| `BLOG_COOKIE_SECURE` | 本地 HTTP 使用 `false`，部署至 HTTPS 时设置为 `true`。 |
| `BLOG_BIND_ADDRESS`、`BLOG_HTTP_PORT`、`BLOG_WEB_DIR` | Compose 的 Nginx 入口地址、主机端口和静态目录。入口默认 `127.0.0.1:8081`。 |

终端中已设置的环境变量优先于 Go 读取的 `.env`。修改 `.env` 后重启对应服务。Compose 内部通过服务名连接数据库，使用 `PGPORT`、`PGDATABASE`、`PGUSER` 和 `POSTGRES_PASSWORD`。本机的 `POSTGRES_DSN` 和 `PGHOST` 供直接运行 Go 使用。

若用 Windows 版 Nginx 手动联调，`BLOG_HTTP_PORT` 只对 Compose 生效。Windows 的 Nginx 监听地址和 `proxy_pass` 在它自己的配置中设置，转发目标应对应 `BLOG_API_PORT`。

## 目录

| 位置 | 职责 |
| --- | --- |
| `services/blog-api/blog.api` | goctl 使用的 HTTP 路由和类型定义 |
| `services/blog-api/internal/handler` | HTTP 参数解析、响应和错误码 |
| `services/blog-api/internal/logic`、`internal/account` | API 业务调用、验证码、密码、会话及 QQ SMTP 发信 |
| `services/interaction-rpc/interaction.proto` | gRPC 服务和消息定义 |
| `services/interaction-rpc/internal/logic` | 评论查询、发表、编辑与归属校验 |
| `services/interaction-rpc/internal/model` | `Comment` 模型和 `CommentRepository` 接口 |
| `services/interaction-rpc/internal/repository`、`services/internal/database` | 评论存储实现、共享 PostgreSQL 连接和迁移 |
| `docs/openapi.yaml` | 对外的 OpenAPI 3.1 HTTP 契约 |
| [数据库设计](database.md) | 账号、验证码、会话和评论模型及 PostgreSQL 迁移 |
| `web/public/index.html` | 由 Go 本地托管或由 Nginx 部署的示例页面 |
| `web/hugo/content/post` 和 `web/hugo/static` | Markdown 文章和静态资源，构建结果在 `web/hugo/public/` |
| `web/hugo/layouts/account/`、`layouts/_partials/myblog/`、`assets/myblog/dynamic.*` | 账号页面、文章评论区、交互和样式 |
| `deploy/nginx` 和 `compose.yaml` | Nginx 路由、镜像构建、服务网络和数据库数据卷 |

## 现有 Docker Compose 示例

账号和评论的整站验收使用上面的原生启动方式。现有 Compose 配置用于静态页和 API 连通性演示。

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
| 公开评论读取 | 浏览器 → Nginx → `blog-api` → gRPC → `interaction-rpc` → PostgreSQL |

如果入口端口被占用，在 `.env` 中修改 `BLOG_HTTP_PORT`。Compose 默认把网站绑定到服务器本机。部署到 Ubuntu 后，可以用 SSH 端口转发先验证，也可以通过 `BLOG_BIND_ADDRESS` 和 `BLOG_HTTP_PORT` 配置对外入口。Ubuntu 上若当前用户需要管理员权限才能访问 Docker，请在命令前加 `sudo`。

服务在后台运行，关掉终端后继续运行。用 `docker compose stop blog-api` 和 `docker compose start blog-api` 停启单个服务。四个服务都使用 `unless-stopped`。PostgreSQL 数据保存在 `postgres-data` 数据卷中。

## 验证账号和评论

1. 在 QQ 邮箱设置中开启 SMTP 并生成客户端授权码。在 Myblog 的 `.env` 填 `BLOG_SMTP_EMAIL` 和 `BLOG_SMTP_PASSWORD`。授权码只填在运行环境。SMTP 地址和端口见 [腾讯云邮件配置表](https://intl.cloud.tencent.com/zh/document/product/1266/71700)。
2. 如果 `BLOG_AUTH_SECRET` 尚未设置，可在 PowerShell 执行 `[Convert]::ToBase64String([Security.Cryptography.RandomNumberGenerator]::GetBytes(32))`，把结果写入 `.env`。安装用 Windows PowerShell 5.1 时，改用 `$key = New-Object byte[] 32; $rng = [Security.Cryptography.RandomNumberGenerator]::Create(); $rng.GetBytes($key); $rng.Dispose(); [Convert]::ToBase64String($key)`。
3. 启动 PostgreSQL，从工作区根目录运行 `.\start-local.cmd`。若 Nginx 已启动，先运行 `.\stop-nginx.cmd`。自定义 Nginx 配置时，`/api/` 应用 `proxy_set_header Host $http_host;` 保留浏览器请求的主机和端口。
4. 打开 [账号页](http://127.0.0.1:25959/account/)。申请验证码，完成注册，登录并保存昵称、简介。打开 [示例文章](http://127.0.0.1:25959/post/start-here/#comments)，发表并编辑一条测试评论。
5. 退出或打开无痕窗口，确认能读到评论。用第二个测试账号登录，确认无法编辑第一账号的评论。重启两个 Go 服务后，确认资料与评论仍然可读。

接口见 [OpenAPI](openapi.yaml)。直接调试接口时，登录返回 Cookie，发评正文只需 `{"body":"测试评论"}`。公开列表返回最近 50 条评论，编辑的路径包含同一文章标识和评论 ID。

`go test ./...` 运行常规检查。若需要验证实库中的验证码过期、重用、并发注册和会话撤销，可用 `BLOG_TEST_POSTGRES_DSN` 指定允许建 schema 的 PostgreSQL 连接串，再运行 `go test ./services/blog-api/internal/account -run TestPostgresAccountLifecycle -v`。测试使用独立临时 schema，发信使用测试替身。

## 设置站主

先通过网站注册并验证自己的邮箱。登录服务器，在 Myblog 根目录执行以下命令。

```sh
sh scripts/admin.sh set-password
sh scripts/admin.sh
```

第一条命令设置或更换独立的运维口令。只将加盐哈希保存在 Git 忽略的 `.myblog-admin-password` 中。第二条命令提示输入注册邮箱、运维口令和确认。已有其他站主时，使用 `sh scripts/admin.sh transfer` 显式转移。Windows 对应入口为 `scripts\windows\admin.cmd`，参数相同。

运维命令读取站点的数据库配置，要求 PostgreSQL 可用。服务器如果只部署二进制，可预先运行 `go build -o bin/myblog-admin ./services/blog-api/cmd/myblog-admin`。网页登录继续使用账号密码。站主在账号页修改的昵称、简介和头像会显示在首页右侧。

头像默认保存到 `var/avatars/`。生产环境可用 `BLOG_AVATAR_DIR` 指定 Go API 可写的持久化目录，备份时同时保存目录和数据库。

## 直接运行 Go 服务并连接本机 PostgreSQL

先启动本机 PostgreSQL，在 `.env` 配好连接并设 `COMMENT_RPC_USE_MEMORY=false`。然后从项目根目录在两个终端运行。Hugo 页面仍由 Nginx 提供。

```powershell
# 终端一。加载 .env 并启动使用 PostgreSQL 的评论服务。
go run ./services/interaction-rpc -f ./services/interaction-rpc/etc/blog.comments.v1.yaml

# 终端二。启动 HTTP API。
go run ./services/blog-api -f ./services/blog-api/etc/blog-api.yaml
```

## 修改接口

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
