package handler

import "sps/internal/auth"

func init() {
	advisor, dean := auth.RoleAdvisor, auth.RoleDean
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/advisor/overview", Want: onlyRoles(200, advisor)},
		rbacRow{Method: "GET", Path: "/api/v1/advisor/students", Want: onlyRoles(200, advisor)},
		rbacRow{Method: "GET", Path: "/api/v1/advisor/rating", Want: onlyRoles(200, advisor)},
		rbacRow{Method: "GET", Path: "/api/v1/students/" + noSuchID, Want: onlyRoles(404, advisor, dean)},
	)
}
