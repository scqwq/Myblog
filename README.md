# Myblog

使用 Hugo 和 Reimu 生成文章、分类和标签页的个人博客。Nginx 提供静态页面，Go 服务处理邮箱注册、个人资料和评论，PostgreSQL 保存账号与评论。

## 本地预览

安装 Hugo Extended 0.161.1 后，在仓库根目录运行 `hugo server --source web/hugo -D`，打开 <http://localhost:1313/> 即可预览页面和草稿。

- [写文章与配置主题](docs/static-site.md)
- [启动整站、配置账号与评论](docs/operations.md)
- [在服务器用 Docker Compose 部署](docs/operations.md#服务器-docker-compose-部署)
- [开发与部署计划](TODO.md)

## 设置站主

首次注册后，可按[站主设置说明](docs/operations.md#设置站主)为自己的账号授予站主权限。

## 许可证

本项目的原创代码采用 [Apache License 2.0](LICENSE)。第三方主题和资源遵循各自的许可。
