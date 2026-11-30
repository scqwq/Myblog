# 静态站点维护

Myblog 的文章由 `web/hugo/` 中的 Hugo 站点构建。Reimu 提供主页、文章卡片、文章详情和目录。浏览器通过 Nginx 读取生成的 HTML，并可通过同一个站点的 `/api/` 访问 Go 服务。

## 配置位置

| 路径 | 改什么 |
| --- | --- |
| `web/hugo/hugo.toml` | 域名 `baseURL`、站点标题、语言、分类与标签、文章 URL 规则、目录标题层级。 |
| `web/hugo/config/_default/params.yml` | 导航 `menu`、壁纸 `banner`、头像 `avatar`、首页文章范围 `mainSections`、分页 `paginate`、目录 `toc`、默认明暗 `dark_mode.enable`、默认字体和阅读主题 `reading`。 |
| `web/hugo/data/covers.yml` | 无单篇封面时使用的图片候选。可以设为 `[]`，此时使用 `banner`。 |
| `web/hugo/data/vendor.yml` | Reimu 依赖资源的路径。图片放大、代码复制等资源默认从站内加载。 |
| `web/hugo/archetypes/default.md` | `hugo new content` 使用的 YAML front matter 模板。 |
| `web/hugo/content/post/` | Markdown 正文。`_index.md` 配置 `/post/` 列表页。 |
| `web/hugo/static/images/`、`static/note_images/`、`static/avatar/` | 站点图片、笔记配图、头像。相对 `web/hugo/` 的 `static/` 会直接映射到网站根目录。 |
| `web/hugo/layouts/`、`assets/myblog/` | 文章列表及外观面板的模板、样式和脚本。 |
| `web/hugo/themes/reimu/` | 从本机参考仓库 `scqwq.github.io` 的主题快照引入，更新主题时保留 Myblog 的外观整合与 Hugo 兼容修改。日常配置写在站点层。 |
| `web/hugo/public/` | Hugo 的生成目录。按下方命令构建时，`--cleanDestinationDir` 清理过期文件。 |
| `deploy/nginx/myblog.conf` | Ubuntu 原生 Nginx 的站点配置。`root` 指向发布目录，`/api/` 转发到 Go HTTP 服务。 |
| `.env`、`services/blog-api/etc/blog-api.yaml`、`services/interaction-rpc/etc/blog.comments.v1.yaml` | Go 服务连接地址和端口，以及 PostgreSQL 连接参数。`.env.example` 是环境变量模板。 |

## 写一篇文章

在 `Myblog/web/hugo` 运行以下命令。本机参考项目已有 Windows 版 Hugo Extended 0.161.1。有独立安装时直接用 `hugo`。使用仓库旁边的版本时，在 PowerShell 中将 `hugo` 换成 `..\..\..\scqwq.github.io\hugo.exe`。

```sh
hugo new content post/my-note.md
hugo server -D --renderToMemory
```

打开 [http://localhost:1313/post/my-note/](http://localhost:1313/post/my-note/)。`-D` 允许预览草稿，`--renderToMemory` 让预览只使用内存。

编辑 `content/post/my-note.md`。下面是可直接使用的示例。

```markdown
---
title: 第一篇 Go 笔记
date: 2026-11-29T20:00:00+08:00
draft: false
categories: [后端]
tags: [Go, 笔记]
cover: images/posts/go-note.webp
comment_id: my-note
---

这里写文章摘要。

<!--more-->

## 第一节

![流程图](/images/posts/flow.webp)
```

- 将封面放到 `static/images/posts/go-note.webp`，正文配图放到 `static/images/posts/flow.webp`。封面可省略。也可以用 `content/post/my-note/index.md`，将正文配图放在同目录并用 `![图示](flow.webp)` 引用。
- 从 `##` 开始写正文章节。默认收录二至四级标题。PC 的目录在右侧，手机点顶部菜单即可看到目录。
- 文件名默认生成 `/post/my-note/`，`slug` 可以改最后一段。迁移旧文章时，用 `url: /post/旧文章地址/` 保留原网址，或用 `aliases: [/post/旧链接/]` 为旧链接生成跳转。`link` 是 Reimu 的文章卡片外链。`comment_id` 用于关联评论，可用小写英文字母、数字和组间连字符，最长 120 个字符。建议发布时明确填写，之后改文件名或文章地址也继续使用同一个值。未填时使用有效的 `slug` 或文件名，其余情况使用文件路径生成的标识。重名会导致构建报错。设置 `comments: false` 可关闭文章评论区。
- 发布时把 `draft` 改成 `false`，日期填当前或过去的时间。Hugo 会根据 `categories` 和 `tags` 将文章加入对应页面。可将内置示例 `start-here.md` 转为草稿或删除。

## 本机用 Nginx 浏览

在 `Myblog/web/hugo` 中构建本机产物。

```powershell
..\..\..\scqwq.github.io\hugo.exe --minify --cleanDestinationDir --baseURL http://127.0.0.1:25959/
```

工作区根目录的 `start-nginx.cmd` 使用 `nginx-1.31.10/conf/myblog.conf`，站点入口是 [http://127.0.0.1:25959/](http://127.0.0.1:25959/)。静态页面由 Nginx 直接从 `web/hugo/public/` 读取。若修改了 Nginx 配置，用 `stop-nginx.cmd` 停止后再启动。整站联调时，先启动 PostgreSQL，再按 [README](../README.md) 运行 `start-local.cmd`。

## Ubuntu 手动发布

在站点域名或服务器 IP 已知后，用 Hugo Extended 0.161.1 构建。用你实际访问的协议和地址替换示例 `baseURL`。如果在本机生成，将 `web/hugo/public/` 的内容传到服务器的发布目录即可。

```sh
cd web/hugo
hugo --minify --cleanDestinationDir --baseURL http://blog.example.com/
sudo install -d -m 0755 /var/www/myblog
sudo rsync -a --delete public/ /var/www/myblog/
```

`/var/www/myblog/` 是静态产物目录。`--delete` 会同步删除已下线的页面，因此这个目录只放生成的站点文件。

将 `deploy/nginx/myblog.conf` 放到服务器的 `/etc/nginx/sites-available/myblog`。把 `server_name _` 改为实际域名或 IP，`proxy_pass` 端口填写 `blog-api` 的监听端口。首次启用时创建站点链接，随后检查配置并重载。

```sh
sudo ln -s /etc/nginx/sites-available/myblog /etc/nginx/sites-enabled/myblog
sudo nginx -t
sudo systemctl reload nginx
```

需要连同后端一起运行时，先启 PostgreSQL，在项目根目录配置 `.env`，然后分别启动评论 RPC 和 HTTP API。两个命令各占一个终端。

```sh
go run ./services/interaction-rpc -f ./services/interaction-rpc/etc/blog.comments.v1.yaml
go run ./services/blog-api -f ./services/blog-api/etc/blog-api.yaml
```

浏览器打开配置的域名或 IP，可分别检查首页、`/post/`、`/categories/`、`/tags/` 和 `/api/hello`。
