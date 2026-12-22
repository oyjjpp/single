DELETE FROM sys_role_api WHERE tenant_id = 1;
DELETE FROM sys_api_resource
WHERE tenant_id = 1
  AND NOT (
    (http_method = 'GET' AND api_path = '/api/v1/admin/menus')
    OR (http_method = 'GET' AND api_path = '/api/v1/admin/users')
    OR (http_method = 'POST' AND api_path = '/api/v1/admin/users')
  );

DELETE rm FROM sys_role_menu rm
JOIN sys_menu m ON m.id = rm.menu_id AND m.tenant_id = rm.tenant_id
WHERE m.tenant_id = 1 AND (
    m.permission IN (
        'system:dept:list', 'system:dept:create', 'system:dept:update', 'system:dept:delete',
        'system:api:list', 'system:api:create', 'system:api:update', 'system:api:delete',
        'system:role:data-scope', 'system:role:assign-api',
        'system:operation-log:list'
    )
    OR m.route_path IN ('/audit', '/audit/operation', '/system/department', '/system/api')
);

DELETE FROM sys_menu
WHERE tenant_id = 1 AND (
    permission IN (
        'system:dept:list', 'system:dept:create', 'system:dept:update', 'system:dept:delete',
        'system:api:list', 'system:api:create', 'system:api:update', 'system:api:delete',
        'system:role:data-scope', 'system:role:assign-api',
        'system:operation-log:list'
    )
    OR route_path IN ('/audit', '/audit/operation', '/system/department', '/system/api')
);

ALTER TABLE sys_api_resource DROP INDEX idx_permission;
ALTER TABLE sys_api_resource ADD UNIQUE KEY uk_permission (tenant_id, permission);
