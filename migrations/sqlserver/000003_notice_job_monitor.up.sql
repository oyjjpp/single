CREATE TABLE sys_notice (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    title VARCHAR(128) NOT NULL,
    content VARCHAR(4000) NOT NULL,
    notice_type TINYINT NOT NULL DEFAULT 1,
    status TINYINT NOT NULL DEFAULT 0,
    created_by BIGINT NOT NULL DEFAULT 0,
    published_at DATETIME2 NULL,
    created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    updated_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    PRIMARY KEY (id)
);
CREATE INDEX idx_tenant_status_sys_notice ON sys_notice (tenant_id, status);

CREATE TABLE sys_job (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    job_name VARCHAR(64) NOT NULL,
    job_code VARCHAR(64) NOT NULL,
    cron_expr VARCHAR(64) NOT NULL,
    handler VARCHAR(64) NOT NULL,
    status TINYINT NOT NULL DEFAULT 0,
    remark VARCHAR(255) NOT NULL DEFAULT '',
    last_run_at DATETIME2 NULL,
    created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    updated_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_tenant_job_code ON sys_job (tenant_id, job_code);

CREATE TABLE sys_job_log (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    job_id BIGINT NOT NULL DEFAULT 0,
    job_name VARCHAR(64) NOT NULL DEFAULT '',
    status TINYINT NOT NULL DEFAULT 1,
    message VARCHAR(512) NOT NULL DEFAULT '',
    started_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    finished_at DATETIME2 NULL,
    duration_ms INT NOT NULL DEFAULT 0,
    PRIMARY KEY (id)
);
CREATE INDEX idx_tenant_job_sys_job_log ON sys_job_log (tenant_id, job_id);
CREATE INDEX idx_started_at_sys_job_log ON sys_job_log (started_at);

INSERT INTO sys_notice (tenant_id, title, content, notice_type, status, created_by, published_at)
SELECT 1, N'欢迎使用管理后台', N'系统已提供登录验证码、通知公告、定时任务、接口文档和运行监控。', 2, 1, 1, SYSUTCDATETIME()
WHERE NOT EXISTS (SELECT 1 FROM sys_notice WHERE tenant_id = 1 AND title = N'欢迎使用管理后台');

INSERT INTO sys_job (tenant_id, job_name, job_code, cron_expr, handler, status, remark)
SELECT 1, N'心跳检查', 'heartbeat', '0 * * * *', 'heartbeat', 0, N'默认停用，启用后每小时执行一次'
WHERE NOT EXISTS (SELECT 1 FROM sys_job WHERE tenant_id = 1 AND job_code = 'heartbeat');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, route_name, route_path, component, permission, icon, sort, visible, status)
SELECT 1, 1, N'通知公告', 2, 'SystemNotice', '/system/notice', 'system/notice/index', 'system:notice:list', 'Bell', 20, 1, 1
WHERE NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:notice:list');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, N'新增公告', 3, 'system:notice:create', 1, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:notice:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:notice:create');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, N'编辑公告', 3, 'system:notice:update', 2, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:notice:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:notice:update');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, N'删除公告', 3, 'system:notice:delete', 3, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:notice:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:notice:delete');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, route_name, route_path, component, permission, icon, sort, visible, status)
SELECT 1, 1, N'定时任务', 2, 'SystemJob', '/system/job', 'system/job/index', 'system:job:list', 'Timer', 21, 1, 1
WHERE NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:job:list');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, N'新增任务', 3, 'system:job:create', 1, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:job:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:job:create');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, N'编辑任务', 3, 'system:job:update', 2, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:job:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:job:update');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, N'执行任务', 3, 'system:job:run', 3, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:job:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:job:run');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, N'删除任务', 3, 'system:job:delete', 4, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:job:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:job:delete');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, route_name, route_path, component, permission, icon, sort, visible, status)
SELECT 1, 1, N'接口文档', 2, 'SystemOpenAPI', '/system/openapi', 'system/openapi/index', 'system:openapi:list', 'Document', 22, 1, 1
WHERE NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:openapi:list');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, route_name, route_path, component, permission, icon, sort, visible, status)
SELECT 1, 1, N'运行监控', 2, 'SystemMonitor', '/system/monitor', 'system/monitor/index', 'system:monitor:list', 'DataLine', 23, 1, 1
WHERE NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:monitor:list');

INSERT INTO sys_role_menu (tenant_id, role_id, menu_id)
SELECT 1, 1, m.id
FROM sys_menu m
WHERE m.tenant_id = 1
  AND NOT EXISTS (
    SELECT 1 FROM sys_role_menu rm
    WHERE rm.tenant_id = 1 AND rm.role_id = 1 AND rm.menu_id = m.id
  );

INSERT INTO sys_api_resource (tenant_id, api_name, api_path, http_method, permission, status, description)
SELECT 1, v.api_name, v.api_path, v.http_method, v.permission, 1, v.description
FROM (
    SELECT N'公告列表' AS api_name, '/api/v1/admin/notices' AS api_path, 'GET' AS http_method, 'system:notice:list' AS permission, N'通知公告列表' AS description
    UNION ALL SELECT N'创建公告', '/api/v1/admin/notices', 'POST', 'system:notice:create', N'创建通知公告'
    UNION ALL SELECT N'更新公告', '/api/v1/admin/notices/:id', 'PUT', 'system:notice:update', N'更新通知公告'
    UNION ALL SELECT N'公告状态', '/api/v1/admin/notices/:id/status', 'PUT', 'system:notice:update', N'发布或撤回公告'
    UNION ALL SELECT N'删除公告', '/api/v1/admin/notices/:id', 'DELETE', 'system:notice:delete', N'删除通知公告'
    UNION ALL SELECT N'任务列表', '/api/v1/admin/jobs', 'GET', 'system:job:list', N'定时任务列表'
    UNION ALL SELECT N'任务处理器', '/api/v1/admin/job-handlers', 'GET', 'system:job:list', N'可用任务处理器'
    UNION ALL SELECT N'任务日志', '/api/v1/admin/job-logs', 'GET', 'system:job:list', N'任务执行记录'
    UNION ALL SELECT N'创建任务', '/api/v1/admin/jobs', 'POST', 'system:job:create', N'创建定时任务'
    UNION ALL SELECT N'更新任务', '/api/v1/admin/jobs/:id', 'PUT', 'system:job:update', N'更新定时任务'
    UNION ALL SELECT N'任务状态', '/api/v1/admin/jobs/:id/status', 'PUT', 'system:job:update', N'启停定时任务'
    UNION ALL SELECT N'执行任务', '/api/v1/admin/jobs/:id/run', 'POST', 'system:job:run', N'立即执行定时任务'
    UNION ALL SELECT N'删除任务', '/api/v1/admin/jobs/:id', 'DELETE', 'system:job:delete', N'删除定时任务'
    UNION ALL SELECT N'接口文档', '/api/v1/admin/openapi.json', 'GET', 'system:openapi:list', N'OpenAPI 文档'
    UNION ALL SELECT N'运行监控', '/api/v1/admin/monitor', 'GET', 'system:monitor:list', N'运行监控快照'
) v
WHERE NOT EXISTS (
    SELECT 1 FROM sys_api_resource a
    WHERE a.tenant_id = 1 AND a.http_method = v.http_method AND a.api_path = v.api_path
);

INSERT INTO sys_role_api (tenant_id, role_id, api_id)
SELECT 1, 1, a.id
FROM sys_api_resource a
WHERE a.tenant_id = 1
  AND NOT EXISTS (
    SELECT 1 FROM sys_role_api ra
    WHERE ra.tenant_id = 1 AND ra.role_id = 1 AND ra.api_id = a.id
  );
