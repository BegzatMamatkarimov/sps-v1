package handler

import "sps/internal/auth"

func init() {
	student, advisor, dean := auth.RoleStudent, auth.RoleAdvisor, auth.RoleDean
	rbacRows = append(rbacRows,
		// a POST without a multipart body is a 422 for students and 403 for everybody else
		rbacRow{Method: "POST", Path: "/api/v1/uploads", Want: onlyRoles(422, student)},
		rbacRow{Method: "GET", Path: "/api/v1/uploads/" + noSuchID, Want: onlyRoles(404, student, advisor, dean)},
	)
}
