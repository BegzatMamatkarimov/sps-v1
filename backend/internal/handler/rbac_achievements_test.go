package handler

import "sps/internal/auth"

const noSuchID = "00000000-0000-0000-0000-000000000000"

func init() {
	student, advisor, dean := auth.RoleStudent, auth.RoleAdvisor, auth.RoleDean
	// an id that does not exist: an allowed role gets 404 (a foreign resource inside an allowed area), the others 403
	notFoundFor := func(roles ...auth.Role) map[string]int { return onlyRoles(404, roles...) }
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/achievements", Want: onlyRoles(200, student)},
		rbacRow{Method: "POST", Path: "/api/v1/achievements", Body: `{}`, Want: onlyRoles(422, student)},
		rbacRow{Method: "GET", Path: "/api/v1/achievements/" + noSuchID, Want: notFoundFor(student, advisor, dean)},
		rbacRow{Method: "PATCH", Path: "/api/v1/achievements/" + noSuchID, Body: `{}`, Want: onlyRoles(422, student)},
		rbacRow{Method: "DELETE", Path: "/api/v1/achievements/" + noSuchID, Want: notFoundFor(student)},
	)
}
