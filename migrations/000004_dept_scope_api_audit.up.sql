ALTER TABLE sys_api_resource DROP INDEX uk_permission;
ALTER TABLE sys_api_resource ADD INDEX idx_permission (tenant_id, permission);

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, route_name, route_path, component, permission, icon, sort, visible, status)
SELECT 1, 1, '部门管理', 2, 'SystemDepartment', '/system/department', 'system/department/index', 'system:dept:list', 'OfficeBuilding', 10, 1, 1
WHERE NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:dept:list');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, route_name, route_path, component, permission, icon, sort, visible, status)
SELECT 1, 1, '接口资源', 2, 'SystemAPI', '/system/api', 'system/api/index', 'system:api:list', 'Connection', 14, 1, 1
WHERE NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:api:list');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, route_name, route_path, component, permission, icon, sort, visible, status)
SELECT 1, 0, '审计日志', 1, '', '/audit', '', '', 'Document', 20, 1, 1
WHERE NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND route_path = '/audit' AND menu_type = 1);

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, route_name, route_path, component, permission, icon, sort, visible, status)
SELECT 1, m.id, '操作日志', 2, 'AuditOperation', '/audit/operation', 'audit/operation/index', 'system:operation-log:list', 'Tickets', 1, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.route_path = '/audit' AND m.menu_type = 1
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:operation-log:list');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '新增部门', 3, 'system:dept:create', 1, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:dept:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:dept:create');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '编辑部门', 3, 'system:dept:update', 2, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:dept:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:dept:update');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '删除部门', 3, 'system:dept:delete', 3, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:dept:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:dept:delete');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '数据权限', 3, 'system:role:data-scope', 6, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:role:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:role:data-scope');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, 'API授权', 3, 'system:role:assign-api', 7, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:role:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:role:assign-api');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '新增接口', 3, 'system:api:create', 1, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:api:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:api:create');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '编辑接口', 3, 'system:api:update', 2, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:api:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:api:update');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '删除接口', 3, 'system:api:delete', 3, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:api:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:api:delete');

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
    SELECT '退出登录' AS api_name, '/api/v1/admin/auth/logout' AS api_path, 'POST' AS http_method, 'system:auth:logout' AS permission, '退出登录' AS description
    UNION ALL SELECT '当前用户', '/api/v1/admin/auth/me', 'GET', 'system:auth:me', '当前用户信息'
    UNION ALL SELECT '当前权限', '/api/v1/admin/auth/permissions', 'GET', 'system:auth:permissions', '当前用户权限编码'
    UNION ALL SELECT '部门选项', '/api/v1/admin/departments', 'GET', 'system:dept:list', '启用部门选项'
    UNION ALL SELECT '部门树', '/api/v1/admin/departments/tree', 'GET', 'system:dept:list', '部门树'
    UNION ALL SELECT '创建部门', '/api/v1/admin/departments', 'POST', 'system:dept:create', '创建部门'
    UNION ALL SELECT '更新部门', '/api/v1/admin/departments/:id', 'PUT', 'system:dept:update', '更新部门'
    UNION ALL SELECT '删除部门', '/api/v1/admin/departments/:id', 'DELETE', 'system:dept:delete', '删除部门'
    UNION ALL SELECT '用户详情', '/api/v1/admin/users/:id', 'GET', 'system:user:detail', '用户详情'
    UNION ALL SELECT '更新用户', '/api/v1/admin/users/:id', 'PUT', 'system:user:update', '更新用户'
    UNION ALL SELECT '删除用户', '/api/v1/admin/users/:id', 'DELETE', 'system:user:delete', '删除用户'
    UNION ALL SELECT '分配用户角色', '/api/v1/admin/users/:id/roles', 'PUT', 'system:user:assign-role', '分配用户角色'
    UNION ALL SELECT '更新用户状态', '/api/v1/admin/users/:id/status', 'PUT', 'system:user:update', '更新用户状态'
    UNION ALL SELECT '角色列表', '/api/v1/admin/roles', 'GET', 'system:role:list', '角色列表'
    UNION ALL SELECT '创建角色', '/api/v1/admin/roles', 'POST', 'system:role:create', '创建角色'
    UNION ALL SELECT '更新角色', '/api/v1/admin/roles/:id', 'PUT', 'system:role:update', '更新角色'
    UNION ALL SELECT '删除角色', '/api/v1/admin/roles/:id', 'DELETE', 'system:role:delete', '删除角色'
    UNION ALL SELECT '角色菜单', '/api/v1/admin/roles/:id/resources', 'GET', 'system:role:detail', '查询角色菜单'
    UNION ALL SELECT '保存角色菜单', '/api/v1/admin/roles/:id/resources', 'PUT', 'system:role:assign', '保存角色菜单'
    UNION ALL SELECT '角色数据权限', '/api/v1/admin/roles/:id/data-scope', 'GET', 'system:role:data-scope', '查询角色数据权限'
    UNION ALL SELECT '保存角色数据权限', '/api/v1/admin/roles/:id/data-scope', 'PUT', 'system:role:data-scope', '保存角色数据权限'
    UNION ALL SELECT '角色接口', '/api/v1/admin/roles/:id/apis', 'GET', 'system:role:assign-api', '查询角色接口授权'
    UNION ALL SELECT '保存角色接口', '/api/v1/admin/roles/:id/apis', 'PUT', 'system:role:assign-api', '保存角色接口授权'
    UNION ALL SELECT '菜单树', '/api/v1/admin/menus/all', 'GET', 'system:menu:list', '管理端菜单树'
    UNION ALL SELECT '创建菜单', '/api/v1/admin/menus', 'POST', 'system:menu:create', '创建菜单'
    UNION ALL SELECT '菜单排序', '/api/v1/admin/menus/sort', 'PUT', 'system:menu:update', '菜单排序'
    UNION ALL SELECT '更新菜单', '/api/v1/admin/menus/:id', 'PUT', 'system:menu:update', '更新菜单'
    UNION ALL SELECT '删除菜单', '/api/v1/admin/menus/:id', 'DELETE', 'system:menu:delete', '删除菜单'
    UNION ALL SELECT '接口列表', '/api/v1/admin/api-resources', 'GET', 'system:api:list', '接口资源列表'
    UNION ALL SELECT '创建接口', '/api/v1/admin/api-resources', 'POST', 'system:api:create', '创建接口资源'
    UNION ALL SELECT '更新接口', '/api/v1/admin/api-resources/:id', 'PUT', 'system:api:update', '更新接口资源'
    UNION ALL SELECT '删除接口', '/api/v1/admin/api-resources/:id', 'DELETE', 'system:api:delete', '删除接口资源'
    UNION ALL SELECT '操作日志', '/api/v1/admin/operation-logs', 'GET', 'system:operation-log:list', '操作日志查询'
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
