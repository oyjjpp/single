DELETE FROM sys_role_api
WHERE tenant_id = 1 AND api_id IN (
    SELECT id FROM sys_api_resource
    WHERE tenant_id = 1 AND api_path IN (
        '/api/v1/admin/notices/published',
        '/api/v1/admin/notices',
        '/api/v1/admin/notices/:id',
        '/api/v1/admin/notices/:id/status',
        '/api/v1/admin/jobs',
        '/api/v1/admin/job-handlers',
        '/api/v1/admin/job-logs',
        '/api/v1/admin/jobs/:id',
        '/api/v1/admin/jobs/:id/status',
        '/api/v1/admin/jobs/:id/run',
        '/api/v1/admin/openapi.json',
        '/api/v1/admin/monitor'
    )
);

DELETE FROM sys_api_resource
WHERE tenant_id = 1 AND api_path IN (
    '/api/v1/admin/notices/published',
    '/api/v1/admin/notices',
    '/api/v1/admin/notices/:id',
    '/api/v1/admin/notices/:id/status',
    '/api/v1/admin/jobs',
    '/api/v1/admin/job-handlers',
    '/api/v1/admin/job-logs',
    '/api/v1/admin/jobs/:id',
    '/api/v1/admin/jobs/:id/status',
    '/api/v1/admin/jobs/:id/run',
    '/api/v1/admin/openapi.json',
    '/api/v1/admin/monitor'
);

DELETE FROM sys_role_menu
WHERE tenant_id = 1 AND menu_id IN (
    SELECT id FROM sys_menu
    WHERE tenant_id = 1 AND permission IN (
        'system:notice:list', 'system:notice:create', 'system:notice:update', 'system:notice:delete',
        'system:job:list', 'system:job:create', 'system:job:update', 'system:job:run', 'system:job:delete',
        'system:openapi:list', 'system:monitor:list'
    )
);

DELETE FROM sys_menu
WHERE tenant_id = 1 AND permission IN (
    'system:notice:list', 'system:notice:create', 'system:notice:update', 'system:notice:delete',
    'system:job:list', 'system:job:create', 'system:job:update', 'system:job:run', 'system:job:delete',
    'system:openapi:list', 'system:monitor:list'
);

DROP TABLE IF EXISTS sys_job_log;
DROP TABLE IF EXISTS sys_job;
DROP TABLE IF EXISTS sys_notice;
