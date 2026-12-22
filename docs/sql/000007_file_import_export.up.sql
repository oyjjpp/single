CREATE TABLE IF NOT EXISTS sys_file (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    tenant_id BIGINT UNSIGNED NOT NULL DEFAULT 0,
    original_name VARCHAR(255) NOT NULL,
    storage_key VARCHAR(255) NOT NULL,
    content_type VARCHAR(128) NOT NULL DEFAULT '',
    size_bytes BIGINT NOT NULL DEFAULT 0,
    created_by BIGINT UNSIGNED NOT NULL DEFAULT 0,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    KEY idx_tenant_created (tenant_id, created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

INSERT INTO sys_menu (tenant_id, parent_id, menu_name, menu_type, route_name, route_path, component, permission, icon, sort, visible, status)
SELECT 1, 1, '文件管理', 2, 'SystemFile', '/system/file', 'system/file/index', 'system:file:list', 'Folder', 19, 1, 1
WHERE NOT EXISTS (SELECT 1 FROM sys_menu WHERE tenant_id = 1 AND permission = 'system:file:list');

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
