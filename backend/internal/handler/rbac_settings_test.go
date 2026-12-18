package handler

import "sps/internal/auth"

func init() {
	dean := auth.RoleDean
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/dean/settings", Want: onlyRoles(200, dean)},
		rbacRow{Method: "PUT", Path: "/api/v1/dean/settings/{key}", Body: `{}`, Want: onlyRoles(422, dean)},
		rbacRow{Method: "PUT", Path: "/api/v1/dean/grade-scale", Body: `{}`, Want: onlyRoles(422, dean)},
		rbacRow{Method: "PUT", Path: "/api/v1/dean/achievement-points", Body: `{}`, Want: onlyRoles(422, dean)},
	)
}
