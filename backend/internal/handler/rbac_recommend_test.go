package handler

import "sps/internal/auth"

func init() {
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/student/events/recommended", Want: onlyRoles(200, auth.RoleStudent)},
	)
}
