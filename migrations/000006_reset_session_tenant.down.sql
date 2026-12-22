DELETE ra FROM sys_role_api ra
JOIN sys_api_resource a ON a.id = ra.api_id AND a.tenant_id = ra.tenant_id
WHERE a.tenant_id = 1 AND a.api_path IN (
    '/api/v1/admin/users/:id/password',
    '/api/v1/admin/sessions',
    '/api/v1/admin/sessions/:id/:id',
    '/api/v1/admin/tenants',
    '/api/v1/admin/tenants/:id',
    '/api/v1/admin/tenants/:id/status'
);

DELETE FROM sys_api_resource
WHERE tenant_id = 1 AND api_path IN (
    '/api/v1/admin/users/:id/password',
    '/api/v1/admin/sessions',
    '/api/v1/admin/sessions/:id/:id',
    '/api/v1/admin/tenants',
    '/api/v1/admin/tenants/:id',
    '/api/v1/admin/tenants/:id/status'
);

DELETE rm FROM sys_role_menu rm
JOIN sys_menu m ON m.id = rm.menu_id AND m.tenant_id = rm.tenant_id
WHERE m.tenant_id = 1 AND m.permission IN (
    'system:user:reset-password',
    'system:session:list', 'system:session:kick',
    'system:tenant:list', 'system:tenant:create', 'system:tenant:update'
);

DELETE FROM sys_menu
WHERE tenant_id = 1 AND (
    permission IN (
        'system:user:reset-password',
        'system:session:list', 'system:session:kick',
        'system:tenant:list', 'system:tenant:create', 'system:tenant:update'
    )
    OR route_path IN ('/system/session', '/system/tenant')
);
