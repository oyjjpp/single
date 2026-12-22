-- sqlserver schema generated from docs/sql/schema.sql
CREATE TABLE sys_tenant (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_code VARCHAR(64) NOT NULL,
    tenant_name VARCHAR(128) NOT NULL,
    status TINYINT NOT NULL DEFAULT 1,
    expire_at DATETIME2 NULL,
    created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    updated_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_tenant_code ON sys_tenant (tenant_code);

CREATE TABLE sys_department (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    parent_id BIGINT NOT NULL DEFAULT 0,
    dept_name VARCHAR(64) NOT NULL,
    leader_user_id BIGINT NOT NULL DEFAULT 0,
    sort INT NOT NULL DEFAULT 0,
    status TINYINT NOT NULL DEFAULT 1,
    created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    updated_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    deleted_at DATETIME2 NULL,
    PRIMARY KEY (id)
);
CREATE INDEX idx_tenant_parent_sys_department ON sys_department (tenant_id, parent_id);

CREATE TABLE sys_admin_user (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    dept_id BIGINT NOT NULL DEFAULT 0,
    username VARCHAR(64) NOT NULL,
    password VARCHAR(255) NOT NULL,
    nickname VARCHAR(64) NOT NULL DEFAULT '',
    avatar VARCHAR(255) NOT NULL DEFAULT '',
    mobile VARCHAR(32) NOT NULL DEFAULT '',
    email VARCHAR(128) NOT NULL DEFAULT '',
    status TINYINT NOT NULL DEFAULT 1,
    is_super TINYINT NOT NULL DEFAULT 0,
    created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    updated_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    deleted_at DATETIME2 NULL,
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_tenant_username ON sys_admin_user (tenant_id, username);
CREATE INDEX idx_tenant_status_sys_admin_user ON sys_admin_user (tenant_id, status);
CREATE INDEX idx_tenant_dept_sys_admin_user ON sys_admin_user (tenant_id, dept_id);

CREATE TABLE sys_user_dept (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    dept_id BIGINT NOT NULL,
    created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_user_dept ON sys_user_dept (tenant_id, user_id, dept_id);
CREATE INDEX idx_dept_sys_user_dept ON sys_user_dept (tenant_id, dept_id);

CREATE TABLE sys_role (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    role_name VARCHAR(64) NOT NULL,
    role_code VARCHAR(64) NOT NULL,
    description VARCHAR(255) NOT NULL DEFAULT '',
    status TINYINT NOT NULL DEFAULT 1,
    sort INT NOT NULL DEFAULT 0,
    created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    updated_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_tenant_role_code ON sys_role (tenant_id, role_code);
CREATE INDEX idx_tenant_status_sys_role ON sys_role (tenant_id, status);

CREATE TABLE sys_user_role (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    role_id BIGINT NOT NULL,
    created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_user_role ON sys_user_role (tenant_id, user_id, role_id);
CREATE INDEX idx_role_sys_user_role ON sys_user_role (tenant_id, role_id);

CREATE TABLE sys_menu (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    parent_id BIGINT NOT NULL DEFAULT 0,
    menu_name VARCHAR(64) NOT NULL,
    menu_type TINYINT NOT NULL,
    route_name VARCHAR(128) NOT NULL DEFAULT '',
    route_path VARCHAR(255) NOT NULL DEFAULT '',
    component VARCHAR(255) NOT NULL DEFAULT '',
    permission VARCHAR(128) NOT NULL DEFAULT '',
    icon VARCHAR(128) NOT NULL DEFAULT '',
    sort INT NOT NULL DEFAULT 0,
    visible TINYINT NOT NULL DEFAULT 1,
    status TINYINT NOT NULL DEFAULT 1,
    keep_alive TINYINT NOT NULL DEFAULT 0,
    is_external TINYINT NOT NULL DEFAULT 0,
    created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    updated_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    PRIMARY KEY (id)
);
CREATE INDEX idx_tenant_parent_sys_menu ON sys_menu (tenant_id, parent_id);
CREATE INDEX idx_tenant_permission_sys_menu ON sys_menu (tenant_id, permission);

CREATE TABLE sys_role_menu (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL,
    role_id BIGINT NOT NULL,
    menu_id BIGINT NOT NULL,
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_role_menu ON sys_role_menu (tenant_id, role_id, menu_id);
CREATE INDEX idx_menu_sys_role_menu ON sys_role_menu (tenant_id, menu_id);

CREATE TABLE sys_api_resource (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    api_name VARCHAR(128) NOT NULL,
    api_path VARCHAR(255) NOT NULL,
    http_method VARCHAR(16) NOT NULL,
    permission VARCHAR(128) NOT NULL,
    status TINYINT NOT NULL DEFAULT 1,
    description VARCHAR(255) NOT NULL DEFAULT '',
    created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    updated_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_method_path ON sys_api_resource (tenant_id, http_method, api_path);
CREATE INDEX idx_permission_sys_api_resource ON sys_api_resource (tenant_id, permission);

CREATE TABLE sys_role_api (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL,
    role_id BIGINT NOT NULL,
    api_id BIGINT NOT NULL,
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_role_api ON sys_role_api (tenant_id, role_id, api_id);
CREATE INDEX idx_api_sys_role_api ON sys_role_api (tenant_id, api_id);

CREATE TABLE sys_role_data_scope (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL,
    role_id BIGINT NOT NULL,
    scope_type VARCHAR(32) NOT NULL,
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_tenant_role ON sys_role_data_scope (tenant_id, role_id);

CREATE TABLE sys_role_data_scope_dept (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL,
    role_id BIGINT NOT NULL,
    dept_id BIGINT NOT NULL,
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_role_dept ON sys_role_data_scope_dept (tenant_id, role_id, dept_id);
CREATE INDEX idx_dept_sys_role_data_scope_dept ON sys_role_data_scope_dept (tenant_id, dept_id);

CREATE TABLE sys_login_log (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    user_id BIGINT NOT NULL DEFAULT 0,
    username VARCHAR(64) NOT NULL DEFAULT '',
    success TINYINT NOT NULL DEFAULT 0,
    ip VARCHAR(64) NOT NULL DEFAULT '',
    user_agent VARCHAR(255) NOT NULL DEFAULT '',
    fail_reason VARCHAR(255) NOT NULL DEFAULT '',
    created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    PRIMARY KEY (id)
);
CREATE INDEX idx_tenant_user_sys_login_log ON sys_login_log (tenant_id, user_id);
CREATE INDEX idx_created_at_sys_login_log ON sys_login_log (created_at);

CREATE TABLE sys_operation_log (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    user_id BIGINT NOT NULL DEFAULT 0,
    username VARCHAR(64) NOT NULL DEFAULT '',
    module VARCHAR(64) NOT NULL DEFAULT '',
    action VARCHAR(64) NOT NULL DEFAULT '',
    method VARCHAR(16) NOT NULL DEFAULT '',
    path VARCHAR(255) NOT NULL DEFAULT '',
    request_summary VARCHAR(512) NOT NULL DEFAULT '',
    success TINYINT NOT NULL DEFAULT 1,
    duration_ms INT NOT NULL DEFAULT 0,
    ip VARCHAR(64) NOT NULL DEFAULT '',
    created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    PRIMARY KEY (id)
);
CREATE INDEX idx_tenant_user_sys_operation_log ON sys_operation_log (tenant_id, user_id);
CREATE INDEX idx_created_at_sys_operation_log ON sys_operation_log (created_at);

CREATE TABLE sys_dict_type (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    dict_name VARCHAR(64) NOT NULL,
    dict_type VARCHAR(64) NOT NULL,
    status TINYINT NOT NULL DEFAULT 1,
    remark VARCHAR(255) NOT NULL DEFAULT '',
    created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    updated_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_tenant_dict_type ON sys_dict_type (tenant_id, dict_type);

CREATE TABLE sys_dict_data (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    dict_type VARCHAR(64) NOT NULL,
    dict_label VARCHAR(128) NOT NULL,
    dict_value VARCHAR(128) NOT NULL,
    sort INT NOT NULL DEFAULT 0,
    status TINYINT NOT NULL DEFAULT 1,
    remark VARCHAR(255) NOT NULL DEFAULT '',
    created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    updated_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    PRIMARY KEY (id)
);
CREATE INDEX idx_tenant_type_sys_dict_data ON sys_dict_data (tenant_id, dict_type);

CREATE TABLE sys_config (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    config_name VARCHAR(128) NOT NULL,
    config_key VARCHAR(128) NOT NULL,
    config_value VARCHAR(1024) NOT NULL DEFAULT '',
    remark VARCHAR(255) NOT NULL DEFAULT '',
    created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    updated_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    PRIMARY KEY (id)
);
CREATE UNIQUE INDEX uk_tenant_config_key ON sys_config (tenant_id, config_key);

CREATE TABLE sys_file (
    id BIGINT IDENTITY(1,1) NOT NULL,
    tenant_id BIGINT NOT NULL DEFAULT 0,
    original_name VARCHAR(255) NOT NULL,
    storage_key VARCHAR(255) NOT NULL,
    content_type VARCHAR(128) NOT NULL DEFAULT '',
    size_bytes BIGINT NOT NULL DEFAULT 0,
    created_by BIGINT NOT NULL DEFAULT 0,
    created_at DATETIME2 NOT NULL DEFAULT SYSUTCDATETIME(),
    PRIMARY KEY (id)
);
CREATE INDEX idx_tenant_created_sys_file ON sys_file (tenant_id, created_at);

