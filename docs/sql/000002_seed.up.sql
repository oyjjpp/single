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
