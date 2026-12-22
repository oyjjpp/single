INSERT INTO sys_tenant (id, tenant_code, tenant_name, status)
VALUES (1, 'default', '默认租户', 1);

INSERT INTO sys_department (id, tenant_id, parent_id, dept_name, sort, status)
VALUES (1, 1, 0, '总部', 0, 1);

INSERT INTO sys_admin_user (
    id, tenant_id, dept_id, username, password, nickname, status, is_super
) VALUES (
    1, 1, 1, 'admin', '$2a$10$eXXEGdYhIK92i71rPY26GuzF84b6KQj2ABO/s0OY8F.qFE4YVQSo.', '超级管理员', 1, 1
);

INSERT INTO sys_role (id, tenant_id, role_name, role_code, description, status, sort)
VALUES (1, 1, '超级管理员', 'super_admin', '租户内全部权限', 1, 0);

INSERT INTO sys_user_role (tenant_id, user_id, role_id)
VALUES (1, 1, 1);

INSERT INTO sys_role_data_scope (tenant_id, role_id, scope_type)
VALUES (1, 1, 'ALL');

INSERT INTO sys_menu (
    id, tenant_id, parent_id, menu_name, menu_type, route_name, route_path, component, permission, icon, sort, visible, status
) VALUES
    (1, 1, 0, '系统管理', 1, '', '/system', '', '', 'Setting', 10, 1, 1),
    (2, 1, 1, '用户管理', 2, 'SystemUser', '/system/user', 'system/user/index', 'system:user:list', 'User', 11, 1, 1),
    (3, 1, 1, '角色管理', 2, 'SystemRole', '/system/role', 'system/role/index', 'system:role:list', 'UserFilled', 12, 1, 1),
    (4, 1, 1, '菜单管理', 2, 'SystemMenu', '/system/menu', 'system/menu/index', 'system:menu:list', 'Menu', 13, 1, 1),
    (5, 1, 2, '新增用户', 3, '', '', '', 'system:user:create', '', 1, 1, 1),
    (6, 1, 2, '编辑用户', 3, '', '', '', 'system:user:update', '', 2, 1, 1),
    (7, 1, 2, '删除用户', 3, '', '', '', 'system:user:delete', '', 3, 1, 1);

INSERT INTO sys_role_menu (tenant_id, role_id, menu_id)
VALUES
    (1, 1, 1),
    (1, 1, 2),
    (1, 1, 3),
    (1, 1, 4),
    (1, 1, 5),
    (1, 1, 6),
    (1, 1, 7);

INSERT INTO sys_api_resource (tenant_id, api_name, api_path, http_method, permission, status, description)
VALUES
    (1, '当前用户菜单', '/api/v1/admin/menus', 'GET', 'system:menu:current', 1, '当前用户可见菜单树'),
    (1, '用户列表', '/api/v1/admin/users', 'GET', 'system:user:list', 1, '用户列表'),
    (1, '创建用户', '/api/v1/admin/users', 'POST', 'system:user:create', 1, '创建用户');

INSERT INTO sys_menu (
    id, tenant_id, parent_id, menu_name, menu_type, route_name, route_path, component, permission, icon, sort, visible, status
) VALUES
    (8, 1, 2, '用户详情', 3, '', '', '', 'system:user:detail', '', 4, 1, 1),
    (9, 1, 2, '分配角色', 3, '', '', '', 'system:user:assign-role', '', 5, 1, 1),
    (10, 1, 3, '新增角色', 3, '', '', '', 'system:role:create', '', 1, 1, 1),
    (11, 1, 3, '编辑角色', 3, '', '', '', 'system:role:update', '', 2, 1, 1),
    (12, 1, 3, '删除角色', 3, '', '', '', 'system:role:delete', '', 3, 1, 1),
    (13, 1, 3, '角色详情', 3, '', '', '', 'system:role:detail', '', 4, 1, 1),
    (14, 1, 3, '角色授权', 3, '', '', '', 'system:role:assign', '', 5, 1, 1),
    (15, 1, 4, '新增菜单', 3, '', '', '', 'system:menu:create', '', 1, 1, 1),
    (16, 1, 4, '编辑菜单', 3, '', '', '', 'system:menu:update', '', 2, 1, 1),
    (17, 1, 4, '删除菜单', 3, '', '', '', 'system:menu:delete', '', 3, 1, 1);

INSERT INTO sys_role_menu (tenant_id, role_id, menu_id)
VALUES
    (1, 1, 8),
    (1, 1, 9),
    (1, 1, 10),
    (1, 1, 11),
    (1, 1, 12),
    (1, 1, 13),
    (1, 1, 14),
    (1, 1, 15),
    (1, 1, 16),
    (1, 1, 17);

-- Explicit IDs do not advance BIGSERIAL sequences.
SELECT setval(pg_get_serial_sequence('sys_tenant', 'id'), (SELECT COALESCE(MAX(id), 1) FROM sys_tenant));
SELECT setval(pg_get_serial_sequence('sys_department', 'id'), (SELECT COALESCE(MAX(id), 1) FROM sys_department));
SELECT setval(pg_get_serial_sequence('sys_admin_user', 'id'), (SELECT COALESCE(MAX(id), 1) FROM sys_admin_user));
SELECT setval(pg_get_serial_sequence('sys_role', 'id'), (SELECT COALESCE(MAX(id), 1) FROM sys_role));
SELECT setval(pg_get_serial_sequence('sys_menu', 'id'), (SELECT COALESCE(MAX(id), 1) FROM sys_menu));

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

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, route_name, route_path, component, permission, icon, sort, visible, status)
SELECT 1, 1, '字典管理', 2, 'SystemDict', '/system/dict', 'system/dict/index', 'system:dict:list', 'Collection', 15, 1, 1
WHERE NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:dict:list');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, route_name, route_path, component, permission, icon, sort, visible, status)
SELECT 1, 1, '系统参数', 2, 'SystemConfig', '/system/config', 'system/config/index', 'system:config:list', 'Tools', 16, 1, 1
WHERE NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:config:list');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, route_name, route_path, component, permission, icon, sort, visible, status)
SELECT 1, m.id, '登录日志', 2, 'AuditLogin', '/audit/login', 'audit/login/index', 'system:login-log:list', 'Notebook', 2, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.route_path = '/audit' AND m.menu_type = 1
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:login-log:list');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '新增字典', 3, 'system:dict:create', 1, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:dict:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:dict:create');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '编辑字典', 3, 'system:dict:update', 2, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:dict:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:dict:update');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '删除字典', 3, 'system:dict:delete', 3, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:dict:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:dict:delete');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '新增参数', 3, 'system:config:create', 1, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:config:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:config:create');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '编辑参数', 3, 'system:config:update', 2, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:config:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:config:update');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '删除参数', 3, 'system:config:delete', 3, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:config:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:config:delete');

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
    SELECT '字典类型列表' AS api_name, '/api/v1/admin/dicts' AS api_path, 'GET' AS http_method, 'system:dict:list' AS permission, '字典类型列表' AS description
    UNION ALL SELECT '创建字典类型', '/api/v1/admin/dicts', 'POST', 'system:dict:create', '创建字典类型'
    UNION ALL SELECT '字典数据列表', '/api/v1/admin/dicts/:id/data', 'GET', 'system:dict:list', '字典数据列表'
    UNION ALL SELECT '更新字典类型', '/api/v1/admin/dicts/:id', 'PUT', 'system:dict:update', '更新字典类型'
    UNION ALL SELECT '删除字典类型', '/api/v1/admin/dicts/:id', 'DELETE', 'system:dict:delete', '删除字典类型'
    UNION ALL SELECT '创建字典数据', '/api/v1/admin/dict-data', 'POST', 'system:dict:create', '创建字典数据'
    UNION ALL SELECT '更新字典数据', '/api/v1/admin/dict-data/:id', 'PUT', 'system:dict:update', '更新字典数据'
    UNION ALL SELECT '删除字典数据', '/api/v1/admin/dict-data/:id', 'DELETE', 'system:dict:delete', '删除字典数据'
    UNION ALL SELECT '参数列表', '/api/v1/admin/configs', 'GET', 'system:config:list', '系统参数列表'
    UNION ALL SELECT '创建参数', '/api/v1/admin/configs', 'POST', 'system:config:create', '创建系统参数'
    UNION ALL SELECT '更新参数', '/api/v1/admin/configs/:id', 'PUT', 'system:config:update', '更新系统参数'
    UNION ALL SELECT '删除参数', '/api/v1/admin/configs/:id', 'DELETE', 'system:config:delete', '删除系统参数'
    UNION ALL SELECT '登录日志', '/api/v1/admin/login-logs', 'GET', 'system:login-log:list', '登录日志查询'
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

INSERT INTO sys_dict_type (tenant_id, dict_name, dict_type, status, remark)
SELECT 1, '通用状态', 'sys_normal_disable', 1, '启用/停用'
WHERE NOT EXISTS (SELECT 1 FROM sys_dict_type WHERE tenant_id = 1 AND dict_type = 'sys_normal_disable');

INSERT INTO sys_dict_data (tenant_id, dict_type, dict_label, dict_value, sort, status, remark)
SELECT 1, 'sys_normal_disable', '启用', '1', 1, 1, ''
WHERE NOT EXISTS (
    SELECT 1 FROM sys_dict_data WHERE tenant_id = 1 AND dict_type = 'sys_normal_disable' AND dict_value = '1'
);

INSERT INTO sys_dict_data (tenant_id, dict_type, dict_label, dict_value, sort, status, remark)
SELECT 1, 'sys_normal_disable', '停用', '0', 2, 1, ''
WHERE NOT EXISTS (
    SELECT 1 FROM sys_dict_data WHERE tenant_id = 1 AND dict_type = 'sys_normal_disable' AND dict_value = '0'
);

INSERT INTO sys_config (tenant_id, config_name, config_key, config_value, remark)
SELECT 1, '站点名称', 'site.name', '管理后台', '页面展示名称'
WHERE NOT EXISTS (SELECT 1 FROM sys_config WHERE tenant_id = 1 AND config_key = 'site.name');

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

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '上传文件', 3, 'system:file:upload', 1, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:file:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:file:upload');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '下载文件', 3, 'system:file:download', 2, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:file:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:file:download');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '删除文件', 3, 'system:file:delete', 3, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:file:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:file:delete');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '导出用户', 3, 'system:user:export', 5, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:user:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:user:export');

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, permission, sort, visible, status)
SELECT 1, m.id, '导入用户', 3, 'system:user:import', 6, 1, 1
FROM sys_menu m
WHERE m.tenant_id = 1 AND m.permission = 'system:user:list'
  AND NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:user:import');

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
    SELECT '文件列表' AS api_name, '/api/v1/admin/files' AS api_path, 'GET' AS http_method, 'system:file:list' AS permission, '文件列表' AS description
    UNION ALL SELECT '上传文件', '/api/v1/admin/files', 'POST', 'system:file:upload', '上传文件'
    UNION ALL SELECT '下载文件', '/api/v1/admin/files/:id/download', 'GET', 'system:file:download', '下载文件'
    UNION ALL SELECT '删除文件', '/api/v1/admin/files/:id', 'DELETE', 'system:file:delete', '删除文件'
    UNION ALL SELECT '导出用户', '/api/v1/admin/users/export', 'GET', 'system:user:export', '导出用户 CSV'
    UNION ALL SELECT '导入模板', '/api/v1/admin/users/import-template', 'GET', 'system:user:import', '下载用户导入模板'
    UNION ALL SELECT '导入用户', '/api/v1/admin/users/import', 'POST', 'system:user:import', '导入用户 CSV'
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

SELECT setval(pg_get_serial_sequence('sys_tenant', 'id'), (SELECT COALESCE(MAX(id), 1) FROM sys_tenant));
SELECT setval(pg_get_serial_sequence('sys_department', 'id'), (SELECT COALESCE(MAX(id), 1) FROM sys_department));
SELECT setval(pg_get_serial_sequence('sys_admin_user', 'id'), (SELECT COALESCE(MAX(id), 1) FROM sys_admin_user));
SELECT setval(pg_get_serial_sequence('sys_role', 'id'), (SELECT COALESCE(MAX(id), 1) FROM sys_role));
SELECT setval(pg_get_serial_sequence('sys_menu', 'id'), (SELECT COALESCE(MAX(id), 1) FROM sys_menu));
