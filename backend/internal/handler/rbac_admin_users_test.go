package handler

import "sps/internal/auth"

func init() {
	dean := auth.RoleDean
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/dean/users", Want: onlyRoles(200, dean)},
		rbacRow{Method: "POST", Path: "/api/v1/dean/users", Body: `{}`, Want: onlyRoles(422, dean)},
		rbacRow{Method: "PATCH", Path: "/api/v1/dean/users/" + noSuchID, Body: `{}`, Want: onlyRoles(422, dean)},
		rbacRow{Method: "POST", Path: "/api/v1/dean/users/" + noSuchID + "/password", Want: onlyRoles(404, dean)},
	)
}
