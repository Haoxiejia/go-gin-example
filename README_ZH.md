# Go Gin Example - 博客 API [![rcard](https://goreportcard.com/badge/github.com/EDDYCJY/go-gin-example)](https://goreportcard.com/report/github.com/EDDYCJY/go-gin-example) [![GoDoc](http://img.shields.io/badge/go-documentation-blue.svg?style=flat-square)](https://godoc.org/github.com/EDDYCJY/go-gin-example) [![License](http://img.shields.io/badge/license-mit-blue.svg?style=flat-square)](https://raw.githubusercontent.com/EDDYCJY/go-gin-example/master/LICENSE)

一个基于 Go 和 Gin 框架的博客 RESTful API 示例，展示分层架构、JWT 认证、Redis 缓存、Excel 导入导出等常见后端开发实践。本项目是 [Gin 实践](https://segmentfault.com/a/1190000013297625) 连载教程的配套示例代码，适合学习和练手。

> 注意：这是教学示例，不是生产级项目。配置里包含默认密码、部分写操作接口未鉴权，上线前需自行加固。

## 项目功能

这是一套**博客后端的 REST API**：给博客前端提供文章、标签的增删改查接口，外加登录认证、图片上传、Excel 导入导出等配套能力。用一句话概括：

> 运营人员登录后可以管理文章和标签、上传图片、导入导出 Excel，读者通过接口获取文章内容。

### 核心功能

1. **用户认证**：`POST /auth` 登录（测试账号 `test / test123`），返回有效期 3 小时的 JWT Token，后续接口靠它鉴权
2. **文章管理**：增删改查、分页列表；查询走 Redis 缓存（1 小时过期）；软删除（标记 `deleted_on`，数据不真删）；生成文章海报（文章信息 + 背景图 + 二维码）
3. **标签管理**：增删改查、分页列表、Redis 缓存、软删除；导出 Excel（`/api/v1/tags/export`）、从 Excel 导入（`/api/v1/tags/import`）
4. **图片上传**：`/api/v1/upload`，校验格式（jpg/jpeg/png）和大小（≤5MB），MD5 重命名

### 配套能力

- **Swagger 文档**：`/swagger/index.html` 可视化查看所有接口
- **静态文件服务**：导出的 Excel、上传的图片、生成的二维码都可通过 URL 直接访问
- **统一响应格式**：所有接口返回 `{code, msg, data}`

各功能的接口细节见下文 [API 接口](#api-接口)，实现结构见 [项目结构](#项目结构)。

## 教程目录

本项目提供 [Gin实践](https://segmentfault.com/a/1190000013297625) 的连载示例代码

1. [Gin实践 连载一 Golang介绍与环境安装](https://book.eddycjy.com/golang/gin/install.html)
2. [Gin实践 连载二 搭建Blog API's（一）](https://book.eddycjy.com/golang/gin/api-01.html)
3. [Gin实践 连载三 搭建Blog API's（二）](https://book.eddycjy.com/golang/gin/api-02.html)
4. [Gin实践 连载四 搭建Blog API's（三）](https://book.eddycjy.com/golang/gin/api-03.html)
5. [Gin实践 连载五 使用JWT进行身份校验](https://book.eddycjy.com/golang/gin/jwt.html)
6. [Gin实践 连载六 编写一个简单的文件日志](https://book.eddycjy.com/golang/gin/log.html)
7. [Gin实践 连载七 Golang优雅重启HTTP服务](https://book.eddycjy.com/golang/gin/reload-http.html)
8. [Gin实践 连载八 为它加上Swagger](https://book.eddycjy.com/golang/gin/swagger.html)
9. [Gin实践 连载九 将Golang应用部署到Docker](https://book.eddycjy.com/golang/gin/golang-docker.html)
10. [Gin实践 连载十 定制 GORM Callbacks](https://book.eddycjy.com/golang/gin/gorm-callback.html)
11. [Gin实践 连载十一 Cron定时任务](https://book.eddycjy.com/golang/gin/cron.html)
12. [Gin实践 连载十二 优化配置结构及实现图片上传](https://book.eddycjy.com/golang/gin/config-upload.html)
13. [Gin实践 连载十三 优化你的应用结构和实现Redis缓存](https://book.eddycjy.com/golang/gin/application-redis.html)
14. [Gin实践 连载十四 实现导出、导入 Excel](https://book.eddycjy.com/golang/gin/excel.html)
15. [Gin实践 连载十五 生成二维码、合并海报](https://book.eddycjy.com/golang/gin/image.html)
16. [Gin实践 连载十六 在图片上绘制文字](https://book.eddycjy.com/golang/gin/font.html)
17. [Gin实践 连载十七 用 Nginx 部署 Go 应用](https://book.eddycjy.com/golang/gin/nginx.html)
18. [Gin实践 番外 Golang交叉编译](https://book.eddycjy.com/golang/gin/cgo.html)
19. [Gin实践 番外 请入门 Makefile](https://book.eddycjy.com/golang/gin/makefile.html)

## 技术栈

| 分类 | 技术 |
|------|------|
| 编程语言 | Go |
| Web 框架 | [Gin](https://github.com/gin-gonic/gin) |
| ORM | [GORM](https://github.com/jinzhu/gorm) |
| 数据库 | MySQL |
| 缓存 | Redis (通过 [Redigo](https://github.com/gomodule/redigo)) |
| 认证 | JWT ([jwt-go](https://github.com/dgrijalva/jwt-go)) |
| 配置管理 | [go-ini](https://github.com/go-ini/ini) |
| API 文档 | [Swagger](https://github.com/swaggo/gin-swagger) |
| Excel 处理 | [excelize](https://github.com/360EntSecGroup-Skylar/excelize), [xlsx](https://github.com/tealeg/xlsx) |
| 图片处理 | [freetype](https://github.com/golang/freetype), [barcode](https://github.com/boombuler/barcode) |
| 参数校验 | [beego/validation](https://github.com/astaxie/beego/validation) |

依赖版本锁定在 `vendor/` 目录中。由于 `go.mod` 声明的是 `go 1.13`，使用较新版本的 Go 编译时建议显式加 `-mod=vendor` 参数。

## 项目结构

采用 `cmd/` + `internal/` 布局，业务代码都在 `internal/` 下，按职责分组：

```
go-gin-example/
├── cmd/
│   └── server/
│       └── main.go             # 应用入口：初始化 + 启动 HTTP 服务
├── conf/
│   └── app.ini                 # 应用配置文件
├── docs/
│   ├── sql/blog.sql            # 数据库表结构
│   └── swagger/                # Swagger 生成文件
├── internal/
│   ├── setting/                # 配置加载（go-ini）
│   ├── logging/                # 文件日志
│   ├── gredis/                 # Redis 客户端（连接池）
│   ├── errcode/                # 错误码与错误信息
│   ├── web/                    # Web 适配：响应封装、参数校验、分页
│   ├── middleware/
│   │   └── jwt/                # JWT 认证中间件
│   ├── models/                 # 数据模型层（GORM）
│   │   ├── article.go
│   │   ├── auth.go
│   │   ├── models.go           # 数据库初始化与自定义回调
│   │   └── tag.go
│   ├── routers/                # 路由注册
│   │   ├── router.go
│   │   └── api/
│   │       ├── auth.go         # 认证接口
│   │       ├── upload.go       # 图片上传接口
│   │       └── v1/
│   │           ├── article.go  # 文章接口
│   │           └── tag.go      # 标签接口
│   ├── service/                # 业务逻辑层
│   │   ├── article/            # 文章 CRUD + 海报生成
│   │   ├── auth/               # 认证与 JWT 签发/解析
│   │   ├── cache/              # Redis 缓存键生成
│   │   ├── export/             # Excel 导出路径
│   │   ├── qrcode/             # 二维码生成
│   │   ├── tag/                # 标签 CRUD
│   │   └── upload/             # 图片上传校验与路径
│   └── pkg/                    # 通用工具
│       ├── file/               # 文件操作
│       └── util/               # MD5 哈希
├── runtime/                    # 运行时产物（日志、上传图片、导出文件）
├── vendor/                     # 依赖源码（锁定老版本）
├── go.mod
├── go.sum
└── README_ZH.md
```

`internal/` 是 Go 的可见性约定：只有本模块内的代码能 import，外部项目无法引用，适合放不打算对外暴露的业务代码。

## 架构设计

项目采用分层架构，依赖方向自上而下：

```
HTTP 请求
    │
    ▼
中间件层（internal/middleware/jwt）
    JWT Token 校验（从 query 参数读取）
    │
    ▼
路由层（internal/routers/api、internal/routers/api/v1）
    请求校验、参数绑定、响应格式化
    │
    ▼
服务层（internal/service/*）
    业务逻辑、缓存管理、跨模型操作
    │
    ▼
模型层（internal/models）
    数据结构、CRUD 方法、GORM 回调
    │
    ▼
存储层
    MySQL（主存储）+ Redis（缓存）
```

`internal/web` 提供统一响应封装和参数校验，被路由层使用；`internal/errcode` 定义错误码，各层共用。

## 功能树

```
Go Gin 博客 API
├── 认证模块
│   └── JWT 登录验证（Token 有效期 3 小时）
├── 文章管理
│   ├── 创建文章
│   ├── 查询文章（带 Redis 缓存）
│   ├── 更新文章
│   ├── 删除文章（软删除）
│   ├── 文章列表（分页）
│   └── 生成文章海报
│       ├── 嵌入二维码
│       ├── 应用背景图
│       ├── 渲染文字叠加
│       └── 保存合成图片
├── 标签管理
│   ├── CRUD 操作
│   │   ├── 创建标签
│   │   ├── 查询标签（分页，带缓存）
│   │   ├── 更新标签
│   │   └── 删除标签（软删除）
│   ├── 导出标签到 Excel
│   └── 从 Excel 导入标签
├── 文件上传
│   └── 图片上传
│       ├── 格式校验 (.jpg, .jpeg, .png)
│       ├── 大小校验（最大 5MB）
│       └── MD5 命名
├── API 文档
│   └── Swagger UI (/swagger/*any)
└── 静态文件服务
    ├── 导出的 Excel 文件 (/export)
    ├── 上传的图片 (/upload/images)
    └── 生成的二维码 (/qrcode)
```

## API 接口

### 公开接口

| 方法 | 接口 | 描述 |
|------|------|------|
| POST | `/auth` | 用户认证，返回 JWT Token |
| GET | `/swagger/*any` | Swagger API 文档 |

### 受保护接口（需要 JWT Token）

Token 通过 **Authorization Header** 传递：`Authorization: Bearer YOUR_TOKEN`，不再使用 query 参数。

#### 标签接口

| 方法 | 接口 | 描述 |
|------|------|------|
| GET | `/api/v1/tags` | 获取标签列表（分页） |
| POST | `/api/v1/tags` | 创建新标签 |
| PUT | `/api/v1/tags/:id` | 根据 ID 更新标签 |
| DELETE | `/api/v1/tags/:id` | 根据 ID 删除标签 |

#### 文章接口

| 方法 | 接口 | 描述 |
|------|------|------|
| GET | `/api/v1/articles` | 获取文章列表（分页） |
| GET | `/api/v1/articles/:id` | 根据 ID 获取文章 |
| POST | `/api/v1/articles` | 创建新文章 |
| PUT | `/api/v1/articles/:id` | 根据 ID 更新文章 |
| DELETE | `/api/v1/articles/:id` | 根据 ID 删除文章 |
| POST | `/api/v1/articles/poster/generate` | 生成带二维码的文章海报 |

#### 上传与导入导出

| 方法 | 接口 | 描述 |
|------|------|------|
| POST | `/api/v1/upload` | 图片上传 |
| POST | `/api/v1/tags/export` | 导出标签到 Excel |
| POST | `/api/v1/tags/import` | 从 Excel 导入标签 |

## 数据库设计

### 数据表

**blog_auth** - 用户认证表
```sql
- id: INT (主键, 自增)
- username: VARCHAR(50) - 用户名
- password: VARCHAR(50) - 密码
```

**blog_tag** - 文章标签表
```sql
- id: INT (主键, 自增)
- name: VARCHAR(100) - 标签名称
- created_on: INT - 创建时间戳
- created_by: VARCHAR(100) - 创建人
- modified_on: INT - 修改时间戳
- modified_by: VARCHAR(100) - 修改人
- deleted_on: INT - 删除时间戳（软删除）
- state: TINYINT - 状态 (0: 禁用, 1: 启用)
```

**blog_article** - 文章表
```sql
- id: INT (主键, 自增)
- tag_id: INT (外键) - 关联标签 ID
- title: VARCHAR(100) - 文章标题
- desc: VARCHAR(255) - 文章简述
- content: TEXT - 文章内容
- cover_image_url: VARCHAR(255) - 封面图片地址
- created_on: INT - 创建时间戳
- created_by: VARCHAR(100) - 创建人
- modified_on: INT - 修改时间戳
- modified_by: VARCHAR(255) - 修改人
- deleted_on: INT - 删除时间戳（软删除）
- state: TINYINT - 状态
```

初始测试账号：`test / test123`（见 `docs/sql/blog.sql`）。

## 配置说明

配置文件位于 `conf/app.ini`：

```ini
[app]
PageSize = 10                    # 分页大小
JwtSecret = 233                  # JWT 签名密钥
PrefixUrl = http://127.0.0.1:8000
RuntimeRootPath = runtime/
ImageSavePath = upload/images/
ImageMaxSize = 5                 # 图片最大大小（MB）
ImageAllowExts = .jpg,.jpeg,.png
ExportSavePath = export/
QrCodeSavePath = qrcode/
FontSavePath = fonts/
LogSavePath = logs/

[server]
RunMode = debug                  # debug 或 release
HttpPort = 8000
ReadTimeout = 60                 # 秒
WriteTimeout = 60                # 秒

[database]
Type = mysql
User = root
Password = rootroot              # 上线前务必修改
Host = 127.0.0.1:3306
Name = blog
TablePrefix = blog_

[redis]
Host = 127.0.0.1:6379
Password =
MaxIdle = 30
MaxActive = 30
IdleTimeout = 200
```

配置中的 `conf/app.ini` 和 `runtime/` 都使用**相对路径**，必须从项目根目录启动应用，否则会找不到配置或写入失败。

## 快速开始

### 环境要求

- Go 1.13+（较新版本请加 `-mod=vendor`）
- MySQL 5.6+
- Redis

### 数据库初始化

1. 创建名为 `blog` 的 MySQL 数据库
2. 执行 SQL 脚本：
```bash
mysql -u root -p blog < docs/sql/blog.sql
```

### 配置修改

1. 编辑 `conf/app.ini` 以匹配你的环境
2. 更新数据库连接信息（默认 `root / rootroot`）
3. 更新 Redis 连接配置

### 运行应用

```bash
# 方式一：编译后运行（产出 ./server）
go build -mod=vendor -o server ./cmd/server
./server

# 方式二：直接运行（推荐，vendor 模式锁定依赖）
go run -mod=vendor ./cmd/server
```

> 注意：入口已移到 `cmd/server/main.go`，项目根目录不再有 `main.go`。GoLand 运行配置中 Package 应填 `github.com/EDDYCJY/go-gin-example/cmd/server`，Working directory 保持为项目根目录。

服务启动在 `http://localhost:8000`，Swagger 文档地址：`http://localhost:8000/swagger/index.html`。

### 使用 Docker

```bash
# 构建镜像
docker build -t go-gin-example .

# 运行容器（容器内 MySQL/Redis 地址需自行配置）
docker run -p 8000:8000 go-gin-example
```

## API 使用示例

### 1. 获取认证 Token

```bash
curl -X POST http://localhost:8000/auth \
  -d "username=test&password=test123"
```

响应：
```json
{
  "code": 200,
  "msg": "ok",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

### 2. 创建标签

```bash
curl -X POST "http://localhost:8000/api/v1/tags" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d "name=Go&created_by=admin&state=1"
```

### 3. 获取标签列表

```bash
curl "http://localhost:8000/api/v1/tags" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

### 4. 创建文章

```bash
curl -X POST "http://localhost:8000/api/v1/articles" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d "tag_id=1&title=Hello Gin&desc=Gin 入门介绍&content=文章内容...&created_by=admin&cover_image_url=http://example.com/image.jpg&state=1"
```

### 5. 上传图片

```bash
curl -X POST http://localhost:8000/api/v1/upload \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -F "image=@/path/to/image.jpg"
```

### 6. 导出标签到 Excel

```bash
curl -X POST http://localhost:8000/api/v1/tags/export \
  -H "Authorization: Bearer YOUR_TOKEN"
```

## 核心设计模式

### 1. 软删除
所有模型使用软删除，通过设置 `deleted_on` 时间戳而非实际删除数据，查询时统一加上 `deleted_on = 0` 条件。

### 2. Redis 缓存
文章和标签数据缓存在 Redis 中，TTL 为 1 小时（3600 秒），以减少数据库负载。

### 3. 服务层模式
业务逻辑分离到 `internal/service/` 下，保持路由处理器精简，专注于请求/响应处理。

### 4. 统一响应格式
所有 API 响应遵循统一格式：
```json
{
  "code": 200,
  "msg": "ok",
  "data": {}
}
```

### 5. 自定义 GORM 回调
`internal/models/models.go` 中替换了 GORM 默认回调，实现自动时间戳管理：
- `CreatedOn` 在创建时设置
- `ModifiedOn` 在修改时更新
- `DeletedOn` 在软删除时设置

### 6. 结构体嵌入
`Article` 和 `Tag` 都嵌入 `Model` 结构体，复用 `ID`、`CreatedOn`、`ModifiedOn`、`DeletedOn` 等公共字段。这是 Go 的组合写法，不同于 Java 的继承。

## 错误码说明

| 错误码 | 描述 |
|--------|------|
| 200 | 成功 |
| 400 | 请求参数无效 |
| 500 | 服务器内部错误 |
| 10001 | 标签已存在 |
| 10003 | 标签不存在 |
| 10011 | 文章不存在 |
| 20001 | Token 验证失败 |
| 20002 | Token 已过期 |
| 20003 | Token 生成错误 |
| 20004 | 认证失败 |
| 30001 | 图片保存失败 |
| 30002 | 图片检查失败 |
| 30003 | 图片格式无效 |

完整错误码见 `internal/errcode/code.go`。

## 开发命令

```bash
# 构建
go build -mod=vendor -o server ./cmd/server

# 运行代码分析
go vet ./...

# 格式化代码（只处理自己的代码，不动 vendor）
gofmt -w cmd internal

# 运行代码检查（需先安装 golint）
golint ./...

# 清理构建产物
rm -f server
```

## 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件。

## 联系我

![image](https://image.eddycjy.com/7074be90379a121746146bc4229819f8.jpg)
