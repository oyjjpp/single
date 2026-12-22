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
