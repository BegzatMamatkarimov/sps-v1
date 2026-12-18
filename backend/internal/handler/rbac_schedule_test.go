package handler

import "sps/internal/auth"

func init() {
	dean, student, teacher := auth.RoleDean, auth.RoleStudent, auth.RoleTeacher
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/dean/schedule", Want: onlyRoles(200, dean)},
		rbacRow{Method: "POST", Path: "/api/v1/dean/schedule", Body: `{}`, Want: onlyRoles(422, dean)},
		rbacRow{Method: "PATCH", Path: "/api/v1/dean/schedule/" + noSuchID, Body: `{}`, Want: onlyRoles(422, dean)},
		rbacRow{Method: "DELETE", Path: "/api/v1/dean/schedule/" + noSuchID, Want: onlyRoles(404, dean)},
		rbacRow{Method: "GET", Path: "/api/v1/schedule/me", Want: onlyRoles(200, student, teacher)},
	)
}
