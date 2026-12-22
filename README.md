# Admin System

Go + Vue 模块化单体管理后台。当前已具备登录鉴权、RBAC、数据权限、系统管理、审计日志、字典参数、文件管理、用户导入导出、在线会话、租户管理、验证码、通知公告、定时任务、接口文档和运行监控，以及登录后的管理端界面，可作为后续业务模块的基础脚手架。

## 技术栈

- 后端：Go 1.26 + Gin + GORM + Zap + Viper
- 数据库：MySQL、PostgreSQL、SQL Server、Oracle，通过 `database.driver` 切换
- 缓存：Redis 或内存，通过 `cache.driver` 切换
- 对象存储：本地、阿里云 OSS、腾讯云 COS、华为云 OBS，通过 `storage.driver` 切换
- 认证：JWT Access Token + Refresh Token，会话写入缓存
- 前端：Vue 3 + TypeScript + Vite + Element Plus + Pinia + Vue Router
- 部署：前端构建产物输出到 `web/admin/dist`，由 Go `embed` 嵌入

## 当前支持的能力

### 认证与会话

- 租户编码 + 用户名 + 密码登录，默认开启图形验证码
- 验证码一次性有效，可通过 `captcha.enabled` 关闭
- Access Token 默认 30 分钟，Refresh Token 默认 7 天
- 前端在接口返回 401 时自动刷新令牌并重试原请求；刷新失败回到登录页
- 退出登录后会话失效
- 连续登录失败 5 次后，同一 IP + 用户名锁定 15 分钟
- 登录成功和失败都会写入登录日志

### 权限模型

- 菜单权限、按钮权限、接口权限分开登记，通过 `module:resource:action` 关联
- 角色可分配菜单、接口和数据范围
- 数据权限支持 `ALL` / `DEPT` / `DEPT_CHILD` / `SELF` / `CUSTOM`
- 多角色数据范围在租户内取并集；`ALL` 仍限制在当前租户
- 超级管理员只在本租户内绕过权限校验
- 未登记接口走路由上的权限码；已登记且停用的接口直接拒绝
- 后端鉴权是最终依据，前端按钮按权限码显示

### 系统管理

- 用户：分页查询、详情、新增、编辑、删除、启停、分配角色、重置密码、CSV 导入导出；查询和导出受数据权限约束。重置密码后该用户全部会话失效
- 在线会话：查看当前租户登录会话，支持踢下线；禁用用户时同步撤销会话
- 租户：默认租户超级管理员可创建租户、维护名称/有效期/启停；创建时初始化总部、管理员、角色、菜单和接口；停用后该租户会话失效
- 角色：增删改查、菜单授权、接口授权、数据权限
- 菜单：目录 / 菜单 / 按钮的树形维护和排序
- 部门：部门树维护，用户表单可选择部门
- 接口资源：登记 HTTP 方法、路径和权限码
- 字典：字典类型和字典数据维护；登录用户可按类型编码读取启用选项。状态列和筛选项使用 `sys_normal_disable`
- 系统参数：按名称、参数键维护配置项。站点名称读取 `site.name`，登录页和登录后布局同步展示
- 文件：按租户隔离元数据和下载；支持上传、下载、删除。头像上传对已登录用户开放，预览接口仅返回当前租户图片。存储后端可切换本地、阿里云、腾讯云、华为云
- 通知公告：维护通知/公告，支持草稿和发布；已发布内容展示在工作台
- 定时任务：按 Cron 调度内置处理器，支持启停、立即执行和执行记录
- 接口文档：提供 OpenAPI JSON，管理端可查看和下载
- 运行监控：查看请求量、错误率、延迟，以及数据库和缓存状态

### 审计与个人中心

- 操作日志：记录写操作的模块、路径、结果、耗时和 IP
- 登录日志：按用户、IP、失败原因和成功/失败筛选
- 个人设置：修改昵称、手机、邮箱、登录密码，并上传头像
- 页面主题：浅色模式、深色模式，刷新后保持

### 管理端界面

- 登录页、工作台、系统管理页、审计页和个人设置
- 动态菜单按当前用户权限生成
- 工作台提供常用功能入口

### 工程能力

- 统一响应 `{code,message,data}`，`code = 0` 表示成功
- 分页结构 `{list,total,page,pageSize}`，`pageSize` 最大 100
- 启动时自动执行数据库迁移和种子数据
- `/healthz`、`/readyz` 健康检查
- 未匹配的 `/api` 返回 JSON 404，其它路径回退到 Vue SPA

## 目录

```text
cmd/server            服务入口
internal/bootstrap    配置、数据库、路由、静态资源
internal/platform     认证、权限、租户、缓存、中间件
internal/modules      业务模块
internal/shared       统一响应、错误和工具
frontend/admin        Vue 管理端
migrations            运行时版本化 SQL
docs/sql              SQL 文档与表结构快照
web/admin/dist        前端构建产物
```

## 本地启动

依赖：Go 1.26+、Node.js 20+、Docker。本地 Compose 将 MySQL 映射到 `3309`、Redis 映射到 `6380`，避免与本机已有服务冲突。

```bash
# 1. 启动 MySQL 和 Redis
docker compose up -d

# 2. 启动后端（会自动执行迁移和种子数据）
go run ./cmd/server

# 3. 另开终端启动前端
cd frontend/admin
npm install
npm run dev
```

- 前端开发地址：http://127.0.0.1:5173
- 后端地址：http://127.0.0.1:8080
- 默认账号：`admin` / `Admin@123456`
- 默认租户：`default`

生产构建：

```bash
make build
./bin/admin-server
```

## 数据库

表结构和种子 SQL 见 [`docs/sql`](docs/sql/README.md)。

- 最终 DDL：[`docs/sql/schema.sql`](docs/sql/schema.sql)
- 种子数据：`docs/sql/000002` 到 `000008` 的 `*.up.sql`
- 运行时迁移脚本仍在 `migrations/`

默认种子包含：

| 数据 | 值 |
| --- | --- |
| 租户 | `default` |
| 部门 | 总部 |
| 角色 | `super_admin` |
| 字典 | `sys_normal_disable` |
| 参数 | `site.name=管理后台` |

## 管理端页面

| 路径 | 说明 |
| --- | --- |
| `/login` | 登录 |
| `/dashboard` | 工作台 |
| `/profile` | 个人设置 |
| `/system/user` | 用户管理 |
| `/system/role` | 角色管理 |
| `/system/menu` | 菜单管理 |
| `/system/department` | 部门管理 |
| `/system/api` | 接口资源 |
| `/system/dict` | 字典管理 |
| `/system/config` | 系统参数 |
| `/system/session` | 在线会话 |
| `/system/tenant` | 租户管理 |
| `/system/file` | 文件管理 |
| `/system/notice` | 通知公告 |
| `/system/job` | 定时任务 |
| `/system/openapi` | 接口文档 |
| `/system/monitor` | 运行监控 |
| `/audit/operation` | 操作日志 |
| `/audit/login` | 登录日志 |

## 已实现接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/healthz` | 存活检查 |
| GET | `/readyz` | 就绪检查 |
| GET | `/api/v1/admin/public/captcha` | 获取登录验证码 |
| POST | `/api/v1/admin/auth/login` | 登录 |
| POST | `/api/v1/admin/auth/refresh` | 刷新 Token |
| POST | `/api/v1/admin/auth/logout` | 退出 |
| GET | `/api/v1/admin/auth/me` | 当前用户 |
| PUT | `/api/v1/admin/auth/profile` | 更新个人资料 |
| PUT | `/api/v1/admin/auth/password` | 修改当前用户密码 |
| POST | `/api/v1/admin/auth/avatar` | 上传当前用户头像 |
| GET | `/api/v1/admin/public/site-config` | 按租户编码读取站点名称 |
| GET | `/api/v1/admin/site-config` | 读取当前租户站点名称 |
| GET | `/api/v1/admin/auth/permissions` | 当前用户权限编码 |
| GET | `/api/v1/admin/menus` | 当前用户菜单树 |
| GET/POST/PUT/DELETE | `/api/v1/admin/users` | 用户增删改查、状态、角色分配、重置密码、CSV 导入导出 |
| GET/DELETE | `/api/v1/admin/sessions` | 在线会话查询与踢下线 |
| GET/POST/PUT | `/api/v1/admin/tenants` | 租户列表、创建、更新和启停 |
| GET/POST/PUT/DELETE | `/api/v1/admin/roles` | 角色增删改查、菜单授权、数据权限、API 授权 |
| GET/POST/PUT/DELETE | `/api/v1/admin/menus` | 管理端菜单增删改查 |
| GET/POST/PUT/DELETE | `/api/v1/admin/departments` | 部门选项、部门树和增删改查 |
| GET/POST/PUT/DELETE | `/api/v1/admin/api-resources` | 接口资源登记 |
| GET | `/api/v1/admin/operation-logs` | 操作日志查询 |
| GET | `/api/v1/admin/login-logs` | 登录日志查询 |
| GET/POST/PUT/DELETE | `/api/v1/admin/dicts` | 字典类型增删改查、字典数据 |
| GET | `/api/v1/admin/dict-options` | 按类型编码读取启用中的字典选项 |
| GET/POST/PUT/DELETE | `/api/v1/admin/configs` | 系统参数增删改查 |
| GET/POST/DELETE | `/api/v1/admin/files` | 文件列表、上传、预览、下载和删除 |
| GET/POST/PUT/DELETE | `/api/v1/admin/notices` | 通知公告增删改查、发布撤回 |
| GET/POST/PUT/DELETE | `/api/v1/admin/jobs` | 定时任务增删改查、启停和立即执行 |
| GET | `/api/v1/admin/job-logs` | 任务执行记录 |
| GET | `/api/v1/admin/openapi.json` | OpenAPI 文档 |
| GET | `/api/v1/admin/monitor` | 运行监控快照 |

## 配置

默认读取 `configs/config.yaml`。`APP_ENV=production` 时读取 `configs/config.prod.yaml`。

可用环境变量覆盖：`DATABASE_DRIVER`、`DATABASE_DSN`、`MYSQL_DSN`、`CACHE_DRIVER`、`REDIS_ADDR`、`REDIS_PASSWORD`、`JWT_SECRET`、`HTTP_ADDR`、`STORAGE_DRIVER`、`STORAGE_LOCAL_DIR`、`CAPTCHA_ENABLED`。

生产环境必须通过环境变量注入数据库 DSN 和 JWT 密钥，不要把真实密钥提交到仓库。

本地开发默认值：

- 数据库：MySQL `127.0.0.1:3309`，库名 `admin_system`，用户 `admin`
- 缓存：Redis `127.0.0.1:6380`
- 对象存储：本地目录 `data/uploads`

切换示例：

```yaml
database:
  driver: postgres
  dsn: "host=127.0.0.1 user=admin password=admin dbname=admin_system port=5433 sslmode=disable"

cache:
  driver: memory

storage:
  driver: aliyun
```

PostgreSQL 可用 `docker compose --profile postgres up -d` 启动，映射端口 `5433`。

## 后续阶段

底座 TODO 中的通用能力已完成。完整清单见 [`docs/TODO.md`](docs/TODO.md)。
