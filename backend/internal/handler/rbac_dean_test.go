package handler

import "sps/internal/auth"

func init() {
	dean := auth.RoleDean
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/dean/analytics", Want: onlyRoles(200, dean)},
		rbacRow{Method: "GET", Path: "/api/v1/dean/students", Want: onlyRoles(200, dean)},
		rbacRow{Method: "GET", Path: "/api/v1/dean/groups", Want: onlyRoles(200, dean)},
	)
}
