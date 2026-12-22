DELETE ra FROM sys_role_api ra
JOIN sys_api_resource a ON a.id = ra.api_id AND a.tenant_id = ra.tenant_id
WHERE a.tenant_id = 1 AND a.api_path IN (
    '/api/v1/admin/files',
    '/api/v1/admin/files/:id',
    '/api/v1/admin/files/:id/download',
    '/api/v1/admin/users/export',
    '/api/v1/admin/users/import-template',
    '/api/v1/admin/users/import'
);

DELETE FROM sys_api_resource
WHERE tenant_id = 1 AND api_path IN (
    '/api/v1/admin/files',
    '/api/v1/admin/files/:id',
    '/api/v1/admin/files/:id/download',
    '/api/v1/admin/users/export',
    '/api/v1/admin/users/import-template',
    '/api/v1/admin/users/import'
);

DELETE rm FROM sys_role_menu rm
JOIN sys_menu m ON m.id = rm.menu_id AND m.tenant_id = rm.tenant_id
WHERE m.tenant_id = 1 AND m.permission IN (
    'system:file:list', 'system:file:upload', 'system:file:download', 'system:file:delete',
    'system:user:export', 'system:user:import'
);

DELETE FROM sys_menu
WHERE tenant_id = 1 AND (
    permission IN (
        'system:file:list', 'system:file:upload', 'system:file:download', 'system:file:delete',
        'system:user:export', 'system:user:import'
    )
    OR route_path = '/system/file'
);

DROP TABLE IF EXISTS sys_file;
