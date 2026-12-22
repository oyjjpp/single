# Admin System

Go + Vue 模块化单体管理后台。当前仓库已完成设计方案中的**第一阶段（项目基础）**，并打通登录、当前用户信息和动态菜单，便于本地启动验证。

## 技术栈

- 后端：Go 1.26 + Gin + GORM + MySQL + Redis + Zap + Viper
- 前端：Vue 3 + TypeScript + Vite + Element Plus + Pinia + Vue Router
- 部署：前端构建产物输出到 `web/admin/dist`，由 Go `embed` 嵌入

## 目录

```text
cmd/server            服务入口
internal/bootstrap    配置、数据库、路由、静态资源
internal/platform     认证、权限、租户、缓存、中间件
internal/modules      业务模块
internal/shared       统一响应、错误和工具
frontend/admin        Vue 管理端
migrations            版本化 SQL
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

## 已实现接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/healthz` | 存活检查 |
| GET | `/readyz` | 就绪检查 |
| POST | `/api/v1/admin/auth/login` | 登录 |
| POST | `/api/v1/admin/auth/refresh` | 刷新 Token |
| POST | `/api/v1/admin/auth/logout` | 退出 |
| GET | `/api/v1/admin/auth/me` | 当前用户 |
| PUT | `/api/v1/admin/auth/profile` | 更新个人资料 |
| PUT | `/api/v1/admin/auth/password` | 修改当前用户密码 |
| GET | `/api/v1/admin/auth/permissions` | 当前用户权限编码 |
| GET | `/api/v1/admin/menus` | 当前用户菜单树 |
| GET/POST/PUT/DELETE | `/api/v1/admin/users` | 用户增删改查、状态、角色分配 |
| GET/POST/PUT/DELETE | `/api/v1/admin/roles` | 角色增删改查、菜单授权、数据权限、API 授权 |
| GET/POST/PUT/DELETE | `/api/v1/admin/menus` | 管理端菜单增删改查 |
| GET/POST/PUT/DELETE | `/api/v1/admin/departments` | 部门选项、部门树和增删改查 |
| GET/POST/PUT/DELETE | `/api/v1/admin/api-resources` | 接口资源登记 |
| GET | `/api/v1/admin/operation-logs` | 操作日志查询 |
| GET | `/api/v1/admin/login-logs` | 登录日志查询 |
| GET/POST/PUT/DELETE | `/api/v1/admin/dicts` | 字典类型增删改查、字典数据 |
| GET | `/api/v1/admin/dict-options` | 按类型编码读取启用中的字典选项 |
| GET/POST/PUT/DELETE | `/api/v1/admin/configs` | 系统参数增删改查 |

未匹配的 `/api` 路径返回 JSON 404，其它路径回退到 Vue SPA。

## 配置

默认读取 `configs/config.yaml`。`APP_ENV=production` 时读取 `configs/config.prod.yaml`。

可用环境变量覆盖：`MYSQL_DSN`、`REDIS_ADDR`、`REDIS_PASSWORD`、`JWT_SECRET`、`HTTP_ADDR`。

生产环境必须通过环境变量注入数据库 DSN 和 JWT 密钥，不要把真实密钥提交到仓库。

前端在访问令牌过期返回 401 时，会使用刷新令牌自动续期并重试原请求；刷新失败则回到登录页。

## 后续阶段

按设计方案继续推进：

1. 租户管理、重置密码和在线会话
2. 文件上传
3. 定时任务、接口文档、验证码、导入导出、通知和监控
