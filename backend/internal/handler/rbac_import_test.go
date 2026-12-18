package handler

import "sps/internal/auth"

func init() {
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/dean/import/students/template", Want: onlyRoles(200, auth.RoleDean)},
		rbacRow{Method: "GET", Path: "/api/v1/dean/import/grades/template", Want: onlyRoles(200, auth.RoleDean)},
		rbacRow{Method: "GET", Path: "/api/v1/dean/import/attendance/template", Want: onlyRoles(200, auth.RoleDean)},
		// a POST without a multipart body reaches the access check first: 422 (file required) for the dean only
		rbacRow{Method: "POST", Path: "/api/v1/dean/import/students", Want: onlyRoles(422, auth.RoleDean)},
		rbacRow{Method: "POST", Path: "/api/v1/dean/import/grades", Want: onlyRoles(422, auth.RoleDean)},
		rbacRow{Method: "POST", Path: "/api/v1/dean/import/attendance", Want: onlyRoles(422, auth.RoleDean)},
	)
}
