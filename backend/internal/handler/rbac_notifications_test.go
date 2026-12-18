package handler

import "sps/internal/auth"

func init() {
	all := []auth.Role{auth.RoleStudent, auth.RoleTeacher, auth.RoleAdvisor, auth.RoleDean}
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/notifications", Want: onlyRoles(200, all...)},
		rbacRow{Method: "GET", Path: "/api/v1/notifications/unread-count", Want: onlyRoles(200, all...)},
		rbacRow{Method: "POST", Path: "/api/v1/notifications/read-all", Want: onlyRoles(204, all...)},
		rbacRow{Method: "POST", Path: "/api/v1/notifications/" + noSuchID + "/read", Want: onlyRoles(404, all...)},
	)
}
