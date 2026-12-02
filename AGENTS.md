# Myblog 开发约定

## 修改范围

- 收到用户明确要求修改代码后，才改动代码。解释、分析、排查或方案讨论默认只读。文档按用户明确要求的范围更新。

## 当前进度与交接

- 当前版本为 **V0.1.1**。
- Hugo + Reimu 已提供首页、文章列表、详情、分类、标签和 404。已迁移旧站文章与配图、MathJax 和 Cyberpunk。文章页的 Cyberpunk 对齐了旧站默认字体、标题配色与前缀、深色正文底、正文组件、图片效果和目录尺寸。桌面右侧可在目录和站主卡片之间切换。外观约定见 [DESIGN.md](DESIGN.md)，站点设置与手动部署见 [静态站维护](docs/static-site.md)。
- 账号页支持邮箱验证码注册、邮箱和密码登录、退出及编辑昵称、简介和头像。登录用户的外观偏好保存在 PostgreSQL，访客偏好保存在浏览器。导航左侧显示当前账号，首页右侧显示站主公开资料。
- 数据库约束仅允许一位站主。站主授权和转移使用交互运维命令，步骤见 [设置站主](README.md#设置站主)。账号、验证码、会话和偏好使用版本化迁移。
- 访客可读评论，登录后可发表，只有作者可编辑。HTTP API 把已验证的身份交给评论 gRPC。文章以稳定的 `comment_id` 关联评论，原中文 URL 可保留。旧匿名评论保留原昵称，`user_id` 可为空。
- 已通过 `go test ./...`、Hugo 构建，以及使用临时 PostgreSQL 和 Nginx 的账号、头像、外观和评论联调。桌面和平板、手机宽度已核对导航与主题排版。真实 QQ 邮件送达和目标服务器验收待完成，另有 7 张旧文配图在源站缺失。
- 本机联调完成后，按 [TODO.md](TODO.md) 推进自动发布和 Docker 部署。

## 目录职责

| 路径 | 用途 |
| --- | --- |
| `services/blog-api/` | HTTP 入口。`internal/handler` 解析请求、鉴权和返回响应，`internal/logic` 处理业务调用和评论 RPC，`internal/account` 管理验证码、密码、会话、资料和 SMTP 发信，`internal/model` 定义账号相关模型。 |
| `services/interaction-rpc/` | 评论 gRPC 服务。`internal/logic` 处理评论查询、发表和编辑，`internal/model` 定义模型和仓储接口，`internal/repository` 提供 PostgreSQL 和内存实现。 |
| `services/internal/appenv/`、`services/internal/database/` | 加载运行配置、连接 PostgreSQL 和执行版本化迁移。SQL 位于 `database/migrations/`。 |
| `services/blog-api/blog.api`、`services/blog-api/internal/handler/routes.go` | 分别是 HTTP 路由及类型定义，以及 goctl 生成的路由注册。 |
| `docs/openapi.yaml`、`services/interaction-rpc/interaction.proto` | 分别是可导入 Apifox 的 HTTP 契约，以及评论 gRPC 的接口定义。 |
| `.env.example`、两个服务各自的 `etc/*.yaml` | 运行配置模板包含 PostgreSQL、QQ SMTP、共享密钥和端口。各服务的 YAML 配置监听地址、超时和 RPC 连接。 |
| `web/hugo/hugo.toml`、`web/hugo/config/_default/params.yml` | 分别配置 Hugo 站点、文章 URL，以及 Reimu 导航和阅读外观。 |
| `web/hugo/layouts/account/`、`web/hugo/layouts/_partials/myblog/`、`web/hugo/assets/myblog/dynamic.*` | 分别存放账号页面、评论区模板、前端交互和样式。 |
| `web/hugo/content/post/`、`web/public/` | 分别存放 Markdown 文章和 Go 联调示例页。Hugo 生成目录为 `web/hugo/public/`。 |
| `deploy/nginx/myblog.conf`、`deploy/nginx/default.conf` | 分别供 Ubuntu 原生 Nginx 和现有 Compose 配置使用。 |
| `scripts/windows/` | Windows 整站启动和评论 RPC 启动脚本，使用工作区的 Hugo、Nginx 和 API 启动入口。 |
| `Dockerfile`、`compose.yaml` | Go 服务镜像和现有部署示例。 |

## 开发注意事项

- 示例页保持简洁，减少小字，去掉装饰性标签、重复说明和占位文案。
- 修改 HTTP 接口时，先改 `blog.api`，用 goctl 重新生成代码，并同步 `docs/openapi.yaml` 的参数、状态码和错误格式。
- 修改 RPC 时，先改 `interaction.proto` 再重新生成代码，保持已有字段编号稳定。生成命令见 README。
- Hugo 构建产物交给 Nginx 托管。`/api/posts/{slug}/comments` 中的 `slug` 对应文章的 `comment_id`。调整文章 URL 或迁移正文时复用原评论标识。
- 连接串、SMTP 授权码和服务端密钥留在运行环境的 `.env`。示例配置见 `.env.example`。

## 开发与测试要求

- 本地联调默认使用 Nginx、两项 Go 服务和 PostgreSQL。`COMMENT_RPC_USE_MEMORY=true` 仅切换评论 RPC 的仓储，账号和会话继续使用 PostgreSQL。
- 验收验证码过期、重用和并发注册、会话撤销、评论归属，以及实库重启后仍能读取账号资料和评论。实库账号测试可用 `BLOG_TEST_POSTGRES_DSN` 在独立 schema 运行，详见 README。
- 提交 Go 改动前运行 `gofmt` 和 `go test ./...`。改动代理规则时，用真实的 Nginx 验证转发。改动 Compose 配置时运行 `docker compose config --quiet`。

## Windows 本地验收

- 启动 PostgreSQL。从工作区根目录 `D:\moresoftware\server\blog` 运行 `.\start-local.cmd`，仓库内入口为 `.\Myblog\scripts\windows\start-local.cmd`。脚本构建 Hugo、启动 Nginx，并为评论 RPC 和 Go HTTP API 各开一个终端。`start-nginx.cmd`、`start-api.cmd` 和 `nginx-1.31.10/conf/myblog.conf` 位于 Myblog 仓库外。
- 注册前在 `.env` 配置 `BLOG_SMTP_EMAIL`、`BLOG_SMTP_PASSWORD` 和 `BLOG_AUTH_SECRET`。前两项使用 QQ 发件邮箱和 SMTP 授权码，API 和 RPC 使用同一份共享密钥。
- Nginx 入口为 `http://127.0.0.1:25959`，`/api/` 转发至 `127.0.0.1:8259`，对应 `BLOG_API_PORT`。先访问 [API 检查](http://127.0.0.1:25959/api/hello)，再测试 [账号页](http://127.0.0.1:25959/account/) 和 [示例文章评论](http://127.0.0.1:25959/post/start-here/#comments)。Apifox 导入 `docs/openapi.yaml`，前置 URL 填 Nginx 入口地址，登录 Cookie 为 `myblog_session`。
- 只查静态页面时，可单独构建 Hugo 并启动 Nginx。检查文章列表、分类、标签、404、桌面右侧目录、手机顶部菜单和刷新后的外观设置。

  ```powershell
  .\scqwq.github.io\hugo.exe --source .\Myblog\web\hugo --minify --cleanDestinationDir --baseURL http://127.0.0.1:25959/
  .\start-nginx.cmd
  ```

- 停止时在两个 Go 服务窗口分别按 `Ctrl+C`，再从工作区根目录运行 `.\stop-nginx.cmd`。PostgreSQL 单独管理。

## 更新记录

- 每个 commit 记录一条，写明日期、短哈希和具体改动。
- 收到明确指示后，可将多条记录合并，并保留对应的 commit 哈希。

- 2026-11-29 `f1c1748` 增加账号、邮箱验证码、会话及评论归属模型，接入 PostgreSQL 版本化迁移，补充数据库设计说明和开发计划。
- 2026-11-29 `a739b54` 接入 Hugo + Reimu 静态站、文章模板、阅读外观设置和 Ubuntu Nginx 配置，补充站点维护与手动发布说明。
- 2026-11-29 `c49db6b` 记录 Windows 静态站启动步骤与页面验收方式。
- 2026-11-30 `45289f7` 将 Windows 整站启动和 RPC 脚本纳入仓库，默认使用 Nginx 与 PostgreSQL，提供内存开关和评论持久化验收步骤。
- 2026-11-30 `e1dab7c` 记录 PostgreSQL 和 Nginx 本地联调步骤及待验收事项。
- 2026-11-30 `51ee9ad` 接入邮箱验证码注册、会话与资料编辑，完成登录后发表和编辑评论，更新 Hugo 页面、OpenAPI 与联调文档。
- 2026-12-01 `c7da1af` 发布 V0.1.0，迁移旧站内容和图片，恢复 Cyberpunk 排版及 MathJax，加入账号外观同步、头像、站主运维命令和左侧账号入口。
- 2026-12-01 `a0a4db5` 发布 V0.1.1，对齐旧站 Cyberpunk 的六级标题、正文背景、图片、正文小组件和移动端样式，恢复右侧目录与站主卡片切换。
- 2026-12-01 `5e26100` 完善 Git 忽略规则，精简 README 并保留运维手册，记录 Docker 与 GHCR 发布计划，添加 Apache 2.0 许可证。
- 2026-12-02 `d77792c` 增加网页 Dockerfile 和两份镜像发布 workflow，支持手动运行或在 main 分支相关文件变更时构建镜像并推送到 GHCR。
- 2026-12-02 `e145bc8` 添加生产 Compose、环境模板和整站启停脚本，记录首次部署步骤，验证已发布镜像的启停和数据持久化。
