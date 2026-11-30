# 数据库设计

账号与会话由 `blog-api` 负责，评论由 `interaction-rpc` 负责。两个服务共用一个 PostgreSQL 数据库，评论通过外键关联账号。文章内容、标签和分类由 Hugo 构建。

## 目录

| 位置 | 职责 |
| --- | --- |
| `services/blog-api/internal/model/` | `User`、`EmailVerification` 和 `Session` 模型。 |
| `services/interaction-rpc/internal/model/comment.go` | 评论模型和仓储接口。 |
| `services/internal/database/migrations/` | 按版本编号组织的建表与升级 SQL。字段类型、索引和约束以这里为准。 |
| `services/internal/database/migrate.go` | PostgreSQL 迁移入口，负责事务、互斥锁和版本记录。 |

## 表和关系

| 表 | 保存什么 | 主要约束 |
| --- | --- | --- |
| `users` | 邮箱、密码哈希、昵称、简介和邮箱验证时间。 | 邮箱去头尾空格并转成小写后唯一。 |
| `email_verifications` | 邮箱、用途、验证码摘要、错误次数、发送时间、过期时间和使用时间。 | 每个邮箱和用途保留一条当前记录。注册成功前允许独立存在。 |
| `sessions` | 登录令牌摘要、账号 ID、创建时间、过期和撤销状态。 | 一个账号可有多条会话。删除账号时清理其会话。 |
| `comments` | 文章标识、作者昵称快照、正文、创建时间、编辑时间和账号 ID。 | 用 `user_id` 关联账号。旧匿名评论的 `user_id` 为 `NULL`。删除账号时保留评论和昵称快照。 |
| `schema_migrations` | 已执行的 SQL 文件名和时间。 | 同一文件只登记一次。 |

## 接入业务时

- 注册时使用 6 位随机验证码。数据库保存 HMAC-SHA-256 摘要。发送新验证码时替换旧记录，创建账号与标记验证码已用放在同一事务内。错误尝试次数也要落库。
- 登录时，服务端生成随机会话令牌，通过 Cookie 发给浏览器，数据库保存 SHA-256 摘要。退出时撤销对应会话。
- 发表评论时从已验证的登录身份获得 `user_id`，编辑时按评论 ID 和用户 ID 检查归属。对外返回资料和评论时使用独立的响应类型，邮箱、验证码摘要和密码哈希留在服务端。
- 评论的 `post_slug` 是稳定的文章标识。迁移 Hugo 时可以单独设置该标识并保留旧链接。

## 迁移方式

评论 RPC 启动时默认连接 PostgreSQL 并自动执行迁移。实库验收使用独立的 PostgreSQL 测试库。连接账号需要对目标库有建立和修改表的权限。在 `.env` 设置 `COMMENT_RPC_USE_MEMORY=true` 后重启 RPC，可临时使用内存仓储。

迁移 `001` 兼容先前通过 GORM 创建的 `comments`，`002` 创建账号相关表，`003` 补充评论归属字段。后续改表时新建编号更大的 SQL 文件，保留历史迁移。
