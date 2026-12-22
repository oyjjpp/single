# SQL 文档

本目录保存当前项目需要查阅的 SQL。

- DDL 只保留最终表结构：[`schema.sql`](schema.sql)
- 种子和权限数据按版本保留 `000002` 到 `000008` 的 `*.up.sql`

服务启动时仍以仓库根目录 `migrations/` 为准。MySQL 使用根目录脚本；PostgreSQL、SQL Server、Oracle 分别使用 `migrations/postgres`、`migrations/sqlserver`、`migrations/oracle`。历史建表和回滚脚本只放在 `migrations/`，不在本目录重复保存。`schema.sql` 仍是 MySQL 最终 DDL。

## 文件说明

| 文件 | 说明 |
| --- | --- |
| `schema.sql` | 当前最终 DDL |
| `000002_seed.up.sql` | 默认租户、总部、超级管理员、基础菜单 |
| `000003_system_crud_permissions.up.sql` | 用户、角色、菜单的按钮权限 |
| `000004_dept_scope_api_audit.up.sql` | 部门、数据权限、接口授权、操作日志相关数据 |
| `000005_dict_config_login_log.up.sql` | 字典、系统参数、登录日志相关数据 |
| `000006_reset_session_tenant.up.sql` | 重置密码、在线会话、租户管理相关数据 |
| `000007_file_import_export.up.sql` | 文件管理、用户导入导出相关数据 |
| `000008_notice_job_monitor.up.sql` | 通知公告、定时任务、接口文档和运行监控相关数据 |

## 当前数据表

| 表名 | 用途 |
| --- | --- |
| `sys_tenant` | 租户 |
| `sys_department` | 部门树 |
| `sys_admin_user` | 后台用户 |
| `sys_user_dept` | 用户兼职部门 |
| `sys_role` | 角色 |
| `sys_user_role` | 用户角色关系 |
| `sys_menu` | 目录、菜单、按钮权限 |
| `sys_role_menu` | 角色菜单授权 |
| `sys_api_resource` | 接口资源登记 |
| `sys_role_api` | 角色接口授权 |
| `sys_role_data_scope` | 角色数据权限类型 |
| `sys_role_data_scope_dept` | 自定义数据权限部门 |
| `sys_login_log` | 登录日志 |
| `sys_operation_log` | 操作日志 |
| `sys_dict_type` | 字典类型 |
| `sys_dict_data` | 字典数据 |
| `sys_config` | 系统参数 |
| `sys_file` | 文件元数据 |
| `sys_notice` | 通知公告 |
| `sys_job` | 定时任务 |
| `sys_job_log` | 任务执行记录 |

## 默认种子

- 租户：`default`，ID `1`
- 部门：总部，ID `1`
- 账号：`admin` / `Admin@123456`，超级管理员
- 角色：`super_admin`，数据权限 `ALL`
- 字典：`sys_normal_disable`，启用=`1`，停用=`0`
- 参数：`site.name=管理后台`

手工初始化空库时，先执行 `schema.sql`，再按顺序执行 `000002` 到 `000008` 的 `*.up.sql`。已有环境继续使用服务自动迁移即可。
