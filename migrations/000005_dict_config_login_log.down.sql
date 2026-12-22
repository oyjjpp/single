DELETE FROM sys_config WHERE tenant_id = 1 AND config_key = 'site.name';
DELETE FROM sys_dict_data WHERE tenant_id = 1 AND dict_type = 'sys_normal_disable';
DELETE FROM sys_dict_type WHERE tenant_id = 1 AND dict_type = 'sys_normal_disable';

DELETE ra FROM sys_role_api ra
JOIN sys_api_resource a ON a.id = ra.api_id AND a.tenant_id = ra.tenant_id
WHERE a.tenant_id = 1 AND a.api_path IN (
    '/api/v1/admin/dicts',
    '/api/v1/admin/dicts/:id',
    '/api/v1/admin/dicts/:id/data',
    '/api/v1/admin/dict-data',
    '/api/v1/admin/dict-data/:id',
    '/api/v1/admin/configs',
    '/api/v1/admin/configs/:id',
    '/api/v1/admin/login-logs'
);

DELETE FROM sys_api_resource
WHERE tenant_id = 1 AND api_path IN (
    '/api/v1/admin/dicts',
    '/api/v1/admin/dicts/:id',
    '/api/v1/admin/dicts/:id/data',
    '/api/v1/admin/dict-data',
    '/api/v1/admin/dict-data/:id',
    '/api/v1/admin/configs',
    '/api/v1/admin/configs/:id',
    '/api/v1/admin/login-logs'
);

DELETE rm FROM sys_role_menu rm
JOIN sys_menu m ON m.id = rm.menu_id AND m.tenant_id = rm.tenant_id
WHERE m.tenant_id = 1 AND m.permission IN (
    'system:dict:list', 'system:dict:create', 'system:dict:update', 'system:dict:delete',
    'system:config:list', 'system:config:create', 'system:config:update', 'system:config:delete',
    'system:login-log:list'
);

DELETE FROM sys_menu
WHERE tenant_id = 1 AND (
    permission IN (
        'system:dict:list', 'system:dict:create', 'system:dict:update', 'system:dict:delete',
        'system:config:list', 'system:config:create', 'system:config:update', 'system:config:delete',
        'system:login-log:list'
    )
    OR route_path IN ('/system/dict', '/system/config', '/audit/login')
);
