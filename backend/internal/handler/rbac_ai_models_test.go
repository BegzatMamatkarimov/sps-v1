package handler

import "sps/internal/auth"

func init() {
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/ai/models", Want: onlyRoles(200, auth.RoleStudent, auth.RoleTeacher)},
		rbacRow{Method: "GET", Path: "/api/v1/dean/ai/status", Want: onlyRoles(200, auth.RoleDean)},
	)
}
