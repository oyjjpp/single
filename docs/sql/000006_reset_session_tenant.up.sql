INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '重置密码', 3, 'system:user:reset-password', 4, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:user:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:user:reset-password');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, route_name, route_path, component, permission, icon, sort, visible, status)
SELECT 1, 1, '在线会话', 2, 'SystemSession', '/system/session', 'system/session/index', 'system:session:list', 'Monitor', 17, 1, 1
WHERE NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:session:list');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '踢下线', 3, 'system:session:kick', 1, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:session:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:session:kick');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, route_name, route_path, component, permission, icon, sort, visible, status)
SELECT 1, 1, '租户管理', 2, 'SystemTenant', '/system/tenant', 'system/tenant/index', 'system:tenant:list', 'OfficeBuilding', 18, 1, 1
WHERE NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:tenant:list');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '新增租户', 3, 'system:tenant:create', 1, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:tenant:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:tenant:create');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '编辑租户', 3, 'system:tenant:update', 2, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:tenant:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:tenant:update');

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
    SELECT '重置用户密码' AS api_name, '/api/v1/admin/users/:id/password' AS api_path, 'PUT' AS http_method, 'system:user:reset-password' AS permission, '管理员重置用户密码' AS description
    UNION ALL SELECT '在线会话列表', '/api/v1/admin/sessions', 'GET', 'system:session:list', '查询当前租户在线会话'
    UNION ALL SELECT '踢下线', '/api/v1/admin/sessions/:id/:id', 'DELETE', 'system:session:kick', '强制下线指定会话'
    UNION ALL SELECT '租户列表', '/api/v1/admin/tenants', 'GET', 'system:tenant:list', '租户列表'
    UNION ALL SELECT '创建租户', '/api/v1/admin/tenants', 'POST', 'system:tenant:create', '创建租户并初始化管理员'
    UNION ALL SELECT '更新租户', '/api/v1/admin/tenants/:id', 'PUT', 'system:tenant:update', '更新租户名称和有效期'
    UNION ALL SELECT '启停租户', '/api/v1/admin/tenants/:id/status', 'PUT', 'system:tenant:update', '启用或停用租户'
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
