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
