---
title: 'Web安全概述'
draft: false
categories: ["专业课"]
cover: "images/covers/7.jpg"
date: 2026-10-29T21:00:00+08:00
lastmod: 2026-10-29T21:00:00+08:00
---

# Web安全

Web 安全是研究网站、Web 应用和 API 中的安全风险，以及如何防止攻击者利用这些风险的一门技术领域。

Web 安全主要研究三个问题：

1. 身份认证（Authentication）：你是谁？服务器怎么确认你的身份？
2. 权限控制（Authorization）：你能访问哪些资源和执行哪些操作？
3. 数据安全：如何防止敏感信息泄露、数据被篡改或恶意输入影响服务器？

要知道的是，Web的后端永远不能全部信任前端传来的信息，**前端不是安全边界**

前端代码会完整下发到浏览器，函数名、接口路径、参数格式、签名逻辑都可能被看到。攻击者**根本不走你的前端**，而是直接对后端接口发任意 HTTP 请求。所以，仅仅留给前端一些接口是不行的，即使是接口，也有可能被恶意注入，并且如果一些设置有着漏洞，很容易就被利用

## 身份认证安全

### 关于Cookie、Session、JWT

**Cookie** 和 **Session** 都是用来在 HTTP 这种“无状态”协议里保存用户状态的，但存储位置和作用不同

#### cookie:

数据存在**客户端浏览器**中，由浏览器保存cookie，存储小段的键值数据，每次请求会自动带给服务器。浏览器中的cookie明文可见，因此安全性不高，所以cookie中的token和服务端的session就来了

Cookie 常设置：

- `HttpOnly`：禁止 JS 读取，降低 XSS 盗取风险
- `Secure`：只通过 HTTPS 发送
- `SameSite`：限制跨站请求携带 Cookie，降低 CSRF 风险

然后Cookie一般会 存 Session ID，服务器用 Session ID 找 Session 数据。Cookie中不会存有所有的Session信息

Token如果是JWT可以存在Cookie中，也可以存在Bearer请求头中，用于登录认证

#### session：

为什么session除了ID、UserID以及过期时间等还要保存其他信息：主要是为了减少数据库查询次数，提高性能。

假设一个用户登录后连续发送 100 次请求。

##### 方案 A：Session 只保存 userId

每次请求都需要：

1. 根据 Session ID 查询 Session。
2. 获取 userId。
3. 根据 userId 查询数据库获取用户信息。

如果每次请求都需要用户名和权限，就可能产生 100 次数据库查询。

##### 方案 B：Session 保存常用用户信息

```
{
  "userId": 1001,
  "username": "admin",
  "role": "user"
}
```

每次请求可以直接从 Session 获取常用信息，不需要重复查询数据库。

#### JWT

JWT（JSON Web Token）是一种用于在客户端和服务器之间安全传递声明信息的 Token 格式，最常见的用途是用户登录认证和接口权限验证。

JWT 与前面讲到的 Session 最大的区别是：

- Session：服务器通常保存登录状态，客户端保存 Session ID。
- JWT：服务器可以不保存登录状态，而是通过验证 JWT 的签名来确认 Token 的真实性。

JWT一般由三部分组成：

头部、载荷、签名

xxxxx.yyyyy.zzzzz

三个部分通过英文句点（.）连接

#### token

当请求非常多时，获取cookie后需要查大量的数据库，会导致消耗非常地大，而使用 JWT 作token可以减少其中的会话查询。

验证用户的是否有权限进入网站，cookie是钱包，包含其他信息，而token是钱包中的门禁卡，token可以存在cookie中，也可以存在Bearer请求头中

**JWT**可以用作token，启动三段式的最后一段签名是防伪的关键，服务器使用一个只有可信签发方掌握的密钥，为 JWT 生成签名。

服务器只需要：

1. 读取 JWT。
2. 使用可信配置的密钥和算法验证签名。
3. 检查 `exp` 是否过期，以及其他必要声明。
4. 根据已验证的身份信息进行权限判断。

如果这些信息已经足够，服务器就不需要再查询数据库，所以即使伪造的 JWT 在格式上完全正确，甚至 Payload 也非常逼真，只要攻击者没有相应签名密钥，就无法伪造出有效签名（前提是服务器正确验证签名、算法和密钥）

## 越权访问

### IDOR:不安全的直接对象引用

服务器虽然确认了用户已经登录，却没有检查这个用户是否有权限访问指定的数据，导致用户可能访问其他人的资源。

如果服务器只验证 Token 是否有效，而没有检查用户是否有权查看请求的用户资料，就可能发生 IDOR

IDOR 是对象级授权漏洞，而越权访问是更大的安全问题类别。IDOR 经常导致水平越权，但也可能导致垂直越权；并不是所有越权漏洞都属于 IDOR。

水平越权：访问其他同级用户的资源

垂直越权：使用更高权限角色的功能

## CORS配置

CORS 配置不当，可能让攻击者控制的网站读取用户在其他网站上的敏感数据。

对于“攻击者控制的网站”，大概指的是攻击者的服务器的Web网站，它可以伪装成正常的网站，也可以直接就是一个“钓鱼网站”，其中当你加载其中的js的时候，可能就会被fetch

#### CORS是什么

CORS（Cross-Origin Resource Sharing，跨源资源共享）是**浏览器**的一套机制：服务器通过响应头告诉浏览器“允许哪个源读取我的响应”。

因为有时候前后端分开开发的端口不同，或者有时候不同域名之间需要相互读取信息，所以CORS会设置自己信任的域名

#### 同源：

 同源要求三者**完全相同**：

- **协议**：`http` vs `https`
- **主机/域名**：`example.com` vs `api.example.com`
- **端口**：`80` vs `8080`

以上都不相同，想用不同源之间相互沟通，则需要 **配置CORS**

#### CORS存在的形式

CORS 配置最终主要体现在 HTTP Response Header（响应头）中的几个键值对。

两个概念：

1. CORS 配置：后端开发者预先定义的一套跨源访问规则。
2. CORS 响应头：服务器根据这些规则，在响应 HTTP 请求时生成的 Header。

也就是说，服务器通常不是提前存储完整的 CORS 响应头，而是存储一套规则，再由中间件动态生成响应头

##### 例子：

前端发送请求，请求头有：

```http
GET /api/user HTTP/1.1
Host: localhost:8000
Origin: http://localhost:3000
```



后端返回

```http
HTTP/1.1 200 OK
Content-Type: application/json
Access-Control-Allow-Origin: http://localhost:3000
Access-Control-Allow-Credentials: true
Vary: Origin
```

这几个响应头就是CORS的一部分

以下是可以携带的响应头以及作用，注意不是所有都要返回，选择返回即可

<img src="/note_images/web_security/image-20261029153115424.png" alt="image-20261029153115424" style="zoom: 67%;" />

这些一般会直接写在代码里，或者保存在配置文件中

### CORS配置不当被攻击

#### 被攻击

假设我们在一个网站有个人信息：`www.bank.com`

然后访问另一个网站`www.evil.com`

结果这个evil的网站有着一段代码，请求个人信息

```javascript
fetch("https://bank.com/api/profile", {
    credentials: "include"
});
```

`credentials: "include"` 表示浏览器可以在满足 Cookie 的 Domain、Path、SameSite 等规则时携带 Cookie。

即使服务器确实返回了请求的这段数据，如果银行没有授权 `https://other.example` 跨源读取响应，浏览器也不会把响应正文交给该网页的 JavaScript。但是问题就在于，如果bank.com偷懒，CORS头设置允许任何网站读，那就爆炸了

#### 为什么正常配置能抵御攻击

##### 需要注意的是

CORS 不等于服务器拒绝请求。

对于某些简单跨源请求，服务器可能已经接收、处理并返回数据，只是浏览器不允许发起请求的网页读取响应。

也就是说，只要配置得当，如果使用

- apifox之类的http请求发送工具，索然apifox可以自行设置header和body，也可以伪造origin，可是apifox无法获取到被攻击用户的 token/cookie，也就是说，被攻击者的浏览器是登陆状态，CORS要做的是读取对应token下的响应（即对应用户的信息），而apifox是无状态的，一开始的攻击就根本没有意义
- 恶意服务器下的 evil.com，其中的js一般是设定为无法伪造origin请求头的，也就是说，只要origin不在白名单上，被攻击者的浏览器收到response时会将CORS的URL白名单和当前URL做比对，若不同则浏览器不会让程序读取响应

#### 会被攻击的情况

危险的常见情况是，服务器把任意 Origin 原样返回，同时允许凭证：

```http
Access-Control-Allow-Origin: https://other.example
Access-Control-Allow-Credentials: true
```

- 任意反射 Origin + 允许凭证
- Origin 白名单匹配不严格
- 允许 `null` Origin + 凭证
- 信任所有子域名

等等，以及一些其他情况，都会以被攻击的隐患

对于null：

多个特殊来源发送请求时都可能显示：`Origin: null`

但是，它们在浏览器内部并不一定属于同一个 Origin。

事实上，不透明源通常被视为彼此不同的源。

只是浏览器在将它们写入 HTTP 请求头时，统一使用了字符串 `null`。

如果服务器仅根据字符串 `null` 放行，就无法区分这两个来源，例如当攻击者使用某些沙箱文档、特殊源环境发送`Origin: null`的时候，如果服务器直接信任 `null` 并允许凭证，就可能错误地授权这些来源。

##### 为防止被攻击，应使用严格的Origin白名单

```go
func CORSMiddleware() gin.HandlerFunc {
    allowed := map[string]bool{
        "https://app.example.com": true,
    }

    return func(c *gin.Context) {
        origin := c.GetHeader("Origin")

        if allowed[origin] {
            c.Header("Access-Control-Allow-Origin", origin)
            c.Header("Access-Control-Allow-Credentials", "true")
            c.Header("Vary", "Origin")
        }

        c.Next()
    }
}
```

#### 不过不得不提的是

如果服务端根本**没设置CORS，那就根本攻击不了**



## Oauth

一般指的是Oauth2.0，用于在一个服务给另一个服务授权的时候使用

主要可分为三个角色，用户（浏览器）、客户端、认证服务器，大体流程如下：

<img src="/note_images/web_security/image-20261029162743229.png" alt="image-20261029162743229" style="zoom:67%;" />

#### 1.为什么登录+展示授权页要返回到浏览器

1. 其中的一个原因是，客户端不一定有可以被访问的后端。
2. 其二，授权服务器必须知道如何连接客户端。如果直接通知，还要考虑客户端地址的可达性以及其他的安全风险，而浏览器重定向则不需要授权服务器主动连接客户端
3. 这样一来，授权服务器不需要知道客户端的地址，全程只做http响应即可，即有请求  -> 返回响应即可，⑤和⑥位置便是这样

#### 2.⑤和⑥

由前面可知，OAuth 授权服务器不需要主动向客户端发送 `access_token`。而是客户端主动请求授权服务器，授权服务器通过 HTTP 响应把 `access_token` 返回给请求方。

在前面中，因为响应是在浏览器主动发起的那条 HTTP 请求上返回的，不需要服务器反过来连接浏览器，因此这里也是这个道理

#### 3.对于code

由于我们需要重定向，并且授权服务器会把其中的授权以url的形式返回，所以如果把access token返回，肯定会在本地浏览器留下日志记录，有一定的安全隐患

code就是授权服务器的**一张单行票**，授权服务器和app后端（客户端）以一定的约束/规则生成，之后返回给浏览器

浏览器会再把这个code递给客户端，然后客户端再给授权服务器，这里注意，**不是平白无故跑一圈**，这样，客户端就能收到http回复，从而让服务器在不知道客户端IP的情况下也能返回access_token并且不在用户的浏览器中留下记录

并且一般情况下，会有一个`client_secret`，如果客户端有一个可信的后端，会连带着返回code + secret，此时则可以确认授权身份

可是如果获取code，并且client_secret泄漏或者说没有可信的后端应用（如纯前端页面或者手机app）还是可能会被劫持token，这里要使用到PKCE了

#### 4.PKCE

客户端有着一串随机数字原始的 `code_verifier`，以及把这串数字hash过的`code_challenge`

##### 1.

原理：当客户端发起授权请求时，浏览器被重定向回授权服务器，此时会携带

```
client_id
redirect_uri
code_challenge
code_challenge_method=S256
```

也就是说，此时授权服务器接收到了challenge了，而只有客户端知道这串数字的原样

##### 2.正常运行，直到code到达客户端的时候

此时客户端要把 code 送回授权服务器，客户端向令牌接口发送：

```
code = 刚收到的授权码
code_verifier = 最初保存的随机字符串
```

对需要客户端认证的机密客户端，还可能另外提供 `client_secret` 等凭据

##### 3.最后，授权服务器进行pkCE校验

计算SHA256(收到的 code_verifier)，将其结果进行Base64URL编码，和之前的challenge比较，匹配且校验通过之后，才会签发access_token

这样，即使攻击者劫持到了code，也无法获取token

##### PKCE是什么？

PKCE（Proof Key for Code Exchange），就是指刚刚引入两个参数，进行hash和校验的过程

#### 5.

然后现在，浏览器就可以正常地访问app后端（客户端），并在其中使用资源服务器的信息了

## SQL注入

SQL 注入（SQLi）是指：服务器在构造 SQL 语句时，**把用户提交的数据错误地当成 SQL 代码执行，导致原本的查询逻辑被改变**。

核心：可以通过“--”进行注释把接口函数对应的查询语句注释掉，然后使用自己的查询语句进行查找。

假设某个路由路由到以下的函数

```go
func GetUser(c *gin.Context) {
    name := c.Query("name")

    sql := "SELECT * FROM users WHERE username = '" + name + "'"

    db.Raw(sql).Scan(&users)
}
```

name就是前端传来的参数，如果不使用对应的前端，而是先查看前端调用的接口，然后使用apifox自定义其中的参数，就有可能实现sql注入 

虽然前端留有接口，可是可以通过修改传入的参数，改变修改查询行为的目的

```sql
# 查询alice
SELECT * FROM users
WHERE username = 'alice';

# 查询所有的用户，因为 1 = 1恒为真
SELECT * FROM users
WHERE username = 'alice' OR 1=1;
```

#### 另一个例子

假如要检验账号和密码：

```sql
SELECT FROM usertable 
WHERE username = "114514" AND psw = "1919810"
```

假设路由中要填的参数为username和psw，我们直接在username中写入:(-- 为注释符号)

```sql
"114514" -- 
```

直接找到用户名就返回了

#### 不同 SQL 语句可能产生的效果

以下示例用来说明 SQL 语法的作用，以及错误拼接可能造成的后果。

| SQL 结构       | 正常用途           | 被不可信输入改变时的风险   |
| -------------- | ------------------ | -------------------------- |
| `OR 1=1`       | 恒真布尔条件       | 扩大查询匹配范围           |
| `AND 1=2`      | 恒假布尔条件       | 让查询条件不成立           |
| `UNION SELECT` | 合并兼容查询的结果 | 使响应包含原查询之外的数据 |
| `ORDER BY`     | 指定排序方式       | 改变排序表达式             |
| `UPDATE`       | 修改数据库记录     | 非预期数据修改             |
| `DELETE`       | 删除数据库记录     | 非预期数据删除             |
| `INSERT`       | 新增记录           | 写入非预期内容             |
| `LIMIT`        | 限制结果数量       | 改变返回记录的范围         |

#### 对于NULL和UNION

UNION合并操作要列相同才可操作成功，此时就使用NULL来探测列数

<img src="/note_images/web_security/image-20261030095843778.png" alt="image-20261030095843778" style="zoom:50%;" />

确定好列数后，在进行类型判断，便可猜出顺序

<img src="/note_images/web_security/image-20261030100057446.png" alt="image-20261030100057446" style="zoom:50%;" />

#### cookie的利用

先使用不同的语句，查看查找成功/不成功的时候的页面

```sql
-- 成功
SELECT cookieID FROM usertable
WHERE cookieID = "whatthef" -- 
-- 不成功
SELECT cookieID FROM usertable
WHERE cookieID = "whatthef" AND 1 = 0 -- 然后把后面的注释掉
```

然后便可对想要的东西进行爆破，这里是查询mima的第一个字符是不是m，我们可以修改为其他查询语句，然后一个个爆破掉

```sql
SELECT cookieID FROM usertable
WHERE cookieID = "whatthef" AND SUBSTRING('mima',1,1) = 'm'
```

##### 这就是“盲注”

盲注还有另一个方法，使用sleep函数，自行设置时间，如果返回较慢，则成功

#### 防注入

##### 参数化查询

这是GORM等工具最常用的手段：

```go

name := c.Query("name")
//此时的 ？ 会让数据库驱动将 name 作为参数值处理，而不是把它直接拼接为 SQL 代码
db.Where("username = ?", name).
    Find(&users)
  
```

但是这并不代表绝对安全，如果使用手动拼接，依然会被注入

```go

name := c.Query("name")
// 这样写谁也保不了你
query := "username = '" + name + "'"
db.Where(query).Find(&users)
  
```

不过GORM也不能保证所有操作都安全，例如动态排序

```go
sort := c.Query("sort")
db.Order(sort).Find(&users)
```

这里让用户直接控制排序表达式，存在风险。更合理的方式是采用白名单

## XSS

XSS:跨站脚本攻击

**核心原理是**：

网站把不可信的用户输入当作 HTML 或 JavaScript 代码执行，导致恶意脚本在其他用户的浏览器中运行。

类似于SQL:

- SQL 注入：不可信输入被数据库当作 SQL 代码执行。

- XSS：不可信输入被浏览器当作网页代码执行

例如，某个网站直接将用户评论插入页面：

```javascript
document.getElementById("comments").innerHTML = userInput;
```

如果没有正确处理输入，就可能产生 XSS 风险。

XSS 主要分为三种类型：

1. 反射型 XSS：恶意输入通过请求进入网页响应，随后被浏览器解释执行。
2. 存储型 XSS：恶意输入被保存在数据库中，其他用户访问相关页面时可能触发。
3. DOM 型 XSS：前端 JavaScript 不安全地操作 DOM，导致恶意输入被解释为代码

#### 例子

- 用户提交：

```
这篇文章写得很好！
```

服务器将评论保存到数据库，浏览器显示：

```
<div class="comment">
  这篇文章写得很好！
</div>
```

这没有问题。

- 但如果用户输入的是：

```
<h2>这是一条被插入的标题</h2>
```

而前端这样处理：

```
const userInput = "<h2>这是一条被插入的标题</h2>";

document.getElementById("comments").innerHTML = userInput;
```

浏览器会把它当作 HTML 进行解析，而不是普通文本。

于是原本应该显示为字符串的数据，变成了一个真实的 HTML 标题元素。此时若是插入的是其他对HTML做手脚的代码，就会实现XSS注入

#### 反射性XSS

假设后端直接拼接：

```go
func Search(c *gin.Context) {
    keyword := c.Query("q")

    c.Header("Content-Type", "text/html; charset=utf-8")
    c.String(200, "<h1>搜索结果："+keyword+"</h1>")
}
```

然后输入`<b>测试内容</b>`

呈现的结果就是：`<h1>你搜索的内容是：<b>测试内容</b></h1>`

#### 存储型XSS

危害最大

不可信内容先保存在数据库中，再被其他用户访问的页面展示出来，典型的就是评论功能，各用户全段不安全地渲染评论，就又有可能发生XSS

存储型 XSS 的重要特点是：不可信内容可以长期存在，并在多次页面访问中被渲染。

**评论区、个人简介、论坛帖子、Markdown 内容展示等都需要注意。**

#### DOM型XSS

主要发生在前端 JavaScript 对 DOM 的操作中。

例如：

```javascript
const params = new URLSearchParams(location.search);
const name = params.get("name");

document.getElementById("welcome").innerHTML = name;
```

这里前端读取 URL 参数，然后直接交给 `innerHTML`。

即使服务器没有将参数拼入 HTML，前端也可能自己引入漏洞。

安全的写法是：

```javascript
const params = new URLSearchParams(location.search);
const name = params.get("name") ?? "";

document.getElementById("welcome").textContent = name;
```

#### 对于token等

由于XSS在网站页面上直接执行脚本，意味着它可能拥有该网页原本具备的一部分访问能力，则有可能会导致严重的个人信息泄漏

## CSRF

CSRF（Cross-Site Request Forgery），中文叫跨站请求伪造，是一种利用用户已有登录状态，诱导浏览器向目标网站发送非预期请求的 Web 安全漏洞。

诱导浏览器向用户已经登录的网站发送请求，利用浏览器自动携带的登录凭证。

和CORS的区别是，它 **不需要接收响应**，仅仅通过对服务器发出请求来攻击

#### 假设你打开恶意网站

`https://evil.example`

这个网站直接发之类让你去访问bank.com，浏览器直接就带着token过去了，并且转账如果不需要确认，则response就不需要了

CORS攻击的问题在于浏览器不允许接收响应，但是CSRF绕过去了

即，如果 evil.example 能够诱导浏览器向银行发送修改账户设置的请求，而银行只依靠 Cookie 判断用户身份，没有验证这个操作是否来自可信的交互流程，那么就可能发生 CSRF。

<img src="/note_images/web_security/image-20261030105004735.png" alt="image-20261030105004735" style="zoom:50%;" />

即：虽然确认了用户身份，但它没有验证这次状态修改请求是否来自被允许的交互流程

而实际能否发生，还取决于 Cookie 的 `SameSite` 设置、浏览器策略、请求类型及服务器其他安全校验。

#### SameSite

这是网络请求中的一个参数，平时开F12也能看到

Samesite = 

- Strict：最严格，浏览器**只在同站请求中携带这个 Cookie**。任何来自第三方网站的请求（包括点击普通链接跳转）都不会附带该 Cookie。
- Lax：宽松模式，也是浏览器的默认模式，
  它允许大部分正常同站请求携带 Cookie，也允许某些跨站顶级导航。
  也就是说：用户在其他网站点击链接，导航到银行网站，通常会携带 `Lax` Cookie
- None：不限制

##### 对于lax

假设请求从 `evil.example` 发往 `bank.example`：

| 请求方式                      | 是否携带显式 `SameSite=Lax` Cookie |
| ----------------------------- | ---------------------------------- |
| 点击链接跳转（GET）           | 通常携带                           |
| `window.location` 跳转（GET） | 通常携带                           |
| 跨站表单 POST                 | 通常不携带                         |
| 跨站 `fetch()` GET            | 不携带                             |
| 跨站 `fetch()` POST           | 不携带                             |
| 跨站 `<img>` 加载图片         | 不携带                             |

因此lax依然有CSRF风险，主要体现在使用GET中的参数对某个功能作修改的情况

以上针对显式配置的 `SameSite=Lax`，并假设其他 Cookie 条件均满足。跨站顶级导航中的安全方法不只有 GET，但 GET 最常见。

## SSRF

#### SSRF是什么

SSRF（Server-Side Request Forgery），中文叫服务器端请求伪造，是一种攻击者通过操纵 Web 应用的输入，让服务器向非预期的地址发送网络请求的安全漏洞

在服务器需要你输入URL的时候，可以输入内网的地址或者其他网络资源的地址，**利用网站的服务器，让服务器代替请求者访问其他网络资源。**

- 例如，假设你开发了一个网站，提供通过 URL 获取图片的功能。

- 后端接收到 URL 后，主动向这个地址发送请求，下载图片并保存。

- 但是，如果后端不限制用户提交的 URL，用户就可能指定其他地址
- 例如http://127.0.0.1:8081/status回环地址

**以此导致用户可以访问服务器中一些资源和操作**

SSRF 的危害取决于 Web 服务器的网络权限和接口如何处理响应。

#### 常见风险

包括：

1. 访问内部服务：服务器访问了外部用户本来无法直接连接的服务。
2. 内部信息泄露：如果接口会返回远程响应内容，可能暴露内部数据。
3. 触发非预期操作：内部服务若缺少认证或防护，可能受到影响。
4. 消耗服务器资源：大量或缓慢的远程请求可能耗尽连接、线程或带宽。
5. 云环境信息暴露：如果云平台的元数据服务没有适当保护，可能造成额外风险。

SRF 也不一定会把远程响应返回给请求者。即使没有直接返回数据，服务器仍可能发起了不应该发生的网络访问，这种情况有时称为 Blind SSRF（盲 SSRF）。

## API安全

#### API安全是一个宽泛概念

API 安全是指保护后端接口，防止未经授权的访问、数据泄露、恶意输入、业务逻辑滥用以及服务资源被不合理消耗。

 SQL 注入、XSS、CSRF、SSRF、IDOR、JWT、Cookie 和 CORS。这些知识**其实都和 API 安全有关。**

API 安全不只关注某一种漏洞，而是关注从客户端发出请求，到服务器处理业务、访问数据库并返回响应的整个过程是否安全。

##### 假设有以下接口：

```go
POST /api/v1/auth/login
GET  /api/v1/users/me
GET  /api/v1/users/1001
POST /api/v1/tasks
PUT  /api/v1/tasks/2001
DELETE /api/v1/tasks/2001
```

正常情况下，前端通过这些接口完成登录、获取用户资料、创建任务和修改任务。

但是，攻击者并不一定需要通过你的前端页面来发送请求。

他们可以直接通过 HTTP 客户端构造请求。因此，后端**必须独立处理安全问题**，不能依赖前端按钮是否可见、表单是否校验通过等条件。

#### 最重要的原则是：

前端发送过来的任何信息，包括 userId、role、价格、资源 ID、请求头，都不能因为来自自己的前端就直接信任。

## 配置安全、信息泄漏

- 配置安全：服务器、框架、数据库、网关等组件的配置是否合理、安全。

- 信息泄漏：系统是否向不应该获得信息的人暴露了敏感数据或内部实现细节

### 配置

可能因为配置错误产生安全风险。

| 配置问题         | 错误示例                     | 可能后果             |
| ---------------- | ---------------------------- | -------------------- |
| 调试模式未关闭   | 生产环境启用 Debug           | 暴露内部信息         |
| 数据库暴露公网   | 数据库监听公网且网络策略过宽 | 增加未授权访问风险   |
| CORS 过度开放    | 任意反射 Origin 并允许凭证   | 跨源敏感数据泄漏     |
| HTTPS 配置不当   | 明文传输登录凭证             | 数据可能被窃听       |
| 默认凭证未更换   | 部署时保留默认账户密码       | 未授权登录           |
| 调试接口开放     | `/debug/pprof` 公网可访问    | 暴露运行时信息       |
| 敏感文件可访问   | 配置、备份文件被公开托管     | 泄漏密钥、数据库信息 |
| 日志记录敏感信息 | 完整记录 JWT 或密码          | 日志泄漏造成凭证风险 |

### 信息泄露

信息泄漏不一定意味着数据库被完整盗取。一个错误信息、一个响应头或一份日志，都可能暴露本来不应该公开的信息

例如：

```go
err := db.First(&user, userID).Error

if err != nil {
    c.JSON(500, gin.H{
        "error": err.Error(),
    })
    return
}
```

这种写法的问题是：直接把内部数据库错误返回给客户端。

因为数据库错误有时候**会包含表名、列名、查询的部分内容**，会造成很大的安全风险

#### 敏感配置文件泄漏

假设服务器上有：

```
DATABASE_HOST=127.0.0.1
DATABASE_USER=app_user
DATABASE_PASSWORD=example-secret
JWT_SECRET=example-key
```

如果部署错误，将包含机密的文件作为静态资源公开，就可能让不应该获得这些信息的人读取

参考migu.cn()
