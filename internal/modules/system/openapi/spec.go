package openapi

// Document is a compact OpenAPI 3 description of the admin APIs.
func Document() map[string]any {
	return map[string]any{
		"openapi": "3.0.3",
		"info": map[string]any{
			"title":       "Admin System API",
			"version":     "1.0.0",
			"description": "模块化单体管理后台接口文档",
		},
		"servers": []map[string]any{
			{"url": "/api/v1/admin"},
		},
		"paths": paths(),
		"components": map[string]any{
			"securitySchemes": map[string]any{
				"bearerAuth": map[string]any{
					"type":         "http",
					"scheme":       "bearer",
					"bearerFormat": "JWT",
				},
			},
		},
	}
}

func paths() map[string]any {
	out := map[string]any{}
	add := func(method, path, summary string, secured bool) {
		item, _ := out[path].(map[string]any)
		if item == nil {
			item = map[string]any{}
			out[path] = item
		}
		op := map[string]any{
			"summary": summary,
			"responses": map[string]any{
				"200": map[string]any{"description": "成功"},
			},
		}
		if secured {
			op["security"] = []map[string][]string{{"bearerAuth": {}}}
		}
		item[method] = op
	}

	add("get", "/public/captcha", "获取登录验证码", false)
	add("get", "/public/site-config", "读取站点名称", false)
	add("post", "/auth/login", "登录", false)
	add("post", "/auth/refresh", "刷新 Token", false)
	add("post", "/auth/logout", "退出登录", true)
	add("get", "/auth/me", "当前用户", true)
	add("put", "/auth/profile", "更新个人资料", true)
	add("put", "/auth/password", "修改当前用户密码", true)
	add("post", "/auth/avatar", "上传头像", true)
	add("get", "/auth/permissions", "当前用户权限编码", true)
	add("get", "/site-config", "当前租户站点名称", true)
	add("get", "/menus", "当前用户菜单树", true)
	add("get", "/notices/published", "已发布通知公告", true)
	add("get", "/notices", "通知公告列表", true)
	add("post", "/notices", "创建通知公告", true)
	add("put", "/notices/{id}", "更新通知公告", true)
	add("put", "/notices/{id}/status", "发布或撤回公告", true)
	add("delete", "/notices/{id}", "删除通知公告", true)
	add("get", "/jobs", "定时任务列表", true)
	add("post", "/jobs", "创建定时任务", true)
	add("put", "/jobs/{id}", "更新定时任务", true)
	add("put", "/jobs/{id}/status", "启停定时任务", true)
	add("post", "/jobs/{id}/run", "立即执行定时任务", true)
	add("delete", "/jobs/{id}", "删除定时任务", true)
	add("get", "/job-logs", "任务执行记录", true)
	add("get", "/job-handlers", "可用任务处理器", true)
	add("get", "/openapi.json", "OpenAPI 文档", true)
	add("get", "/monitor", "运行监控快照", true)
	add("get", "/users", "用户列表", true)
	add("post", "/users", "创建用户", true)
	add("get", "/roles", "角色列表", true)
	add("get", "/dicts", "字典类型列表", true)
	add("get", "/configs", "系统参数列表", true)
	add("get", "/files", "文件列表", true)
	add("get", "/operation-logs", "操作日志", true)
	add("get", "/login-logs", "登录日志", true)
	return out
}
