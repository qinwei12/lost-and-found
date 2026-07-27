# 失物招领系统 - 后端

基于 Go + Gin + GORM 的失物招领平台后端 API 服务。

## 技术栈

| 组件 | 技术 |
|------|------|
| 语言 | Go 1.26 |
| Web 框架 | [Gin](https://github.com/gin-gonic/gin) |
| ORM | [GORM](https://gorm.io/) |
| 数据库 | PostgreSQL |
| 认证 | JWT (golang-jwt) + bcrypt |
| API 文档 | Swagger (swaggo/gin-swagger) |
| 配置管理 | Viper |
| 图标 | Iconify (Material Design Icons) |

## 项目结构

```
backend/
├── main.go                      # 入口
├── config/
│   ├── config.go                # Viper 配置加载
│   ├── config.yaml              # 应用配置（不提交 Git）
│   ├── config.yaml.example      # 配置模板
│   ├── db.go                    # 数据库连接
│   └── init.sql                 # 分类预设数据
├── controller/
│   ├── users_controller.go      # 用户：注册、登录、信息管理
│   ├── categories_controller.go # 分类：树形列表、详情
│   ├── items_controller.go      # 物品：CRUD、状态管理
│   ├── claim_controller.go      # 认领：发起、审批、完成
│   └── favorites_controller.go  # 收藏：收藏、取消、列表
├── models/
│   ├── users.go                 # 用户模型
│   └── categories.go            # 分类模型（两级、自引用）
├── router/
│   └── router.go                # 路由注册 + Swagger UI
├── utils/
│   ├── utils.go                 # bcrypt 密码哈希
│   └── jwt.go                   # JWT 生成与解析
├── global/
│   └── global.go                # 全局变量（DB 实例）
├── docs/                        # Swagger 自动生成文档
├── .air.toml                    # Air 热重载配置
└── .gitignore
```

## 快速开始

### 1. 环境要求

- Go 1.26+
- PostgreSQL 16+

### 2. 克隆项目

```bash
git clone <repo-url>
cd lost-and-found/backend
```

### 3. 安装依赖

```bash
go mod download
```

### 4. 配置数据库

```bash
# 复制配置模板
cp config/config.yaml.example config/config.yaml

# 编辑 config.yaml，修改为你的数据库连接信息
# database:
#   host: postgresql://<user>:<password>@<host>/<dbname>?sslmode=require
```

### 5. 初始化数据库

创建数据库后，执行分类预设数据：

```bash
psql -h <host> -U <user> -d <dbname> -f config/init.sql
```

### 6. 启动服务

```bash
# 开发模式（修改代码自动重启）
air

# 或直接运行
go run main.go
```

服务默认运行在 `http://localhost:9001`。

## API 文档

启动服务后访问：

```
http://localhost:9001/swagger/index.html
```

Swagger UI 提供所有接口的在线文档和调试功能。

### 接口概览

| 模块 | 路径 | 接口数 |
|------|------|-------|
| 用户 | `/api/v1/users` | 6 |
| 分类 | `/api/v1/categories` | 2 |
| 物品 | `/api/v1/items` | 6 |
| 认领 | `/api/v1/claims` | 6 |
| 收藏 | `/api/v1/favorites` | 3 |

### 认证说明

需要登录的接口在 Swagger UI 中点击右上角 **Authorize** 按钮，填入 Token：

```
Bearer eyJhbGciOiJIUzI1NiIs...
```

Token 通过注册或登录接口获取，有效期 7 天。

## 开发指南

### 添加新接口

1. 在 `models/` 中定义数据模型
2. 在 `controller/` 中实现处理函数，添加 Swagger 注解
3. 在 `router/router.go` 中注册路由
4. 运行 `swag init -g main.go -d ./ --parseDependency` 更新文档

### 热重载

项目已配置 [Air](https://github.com/air-verse/air)，修改 `.go` 文件保存后自动编译重启：

```bash
air
```

### 项目当前进度

| 模块 | 接口 | 状态 |
|------|------|------|
| 用户注册 | POST `/users/register` | ✅ 完成 |
| 用户登录 | POST `/users/login` | ✅ 完成 |
| 分类列表 | GET `/categories/` | ✅ 完成 |
| 其余接口 | — | 🚧 待实现 |

## 安全

- 密码使用 bcrypt 哈希存储，不可逆
- JWT Token 签名密钥在 `config.yaml` 中配置
- 敏感账户信息不进入 Git（`config.yaml` 已加入 `.gitignore`）

## License

MIT