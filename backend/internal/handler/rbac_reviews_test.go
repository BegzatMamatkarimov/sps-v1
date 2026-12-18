package handler

import "sps/internal/auth"

func init() {
	advisor := auth.RoleAdvisor
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/advisor/reviews", Want: onlyRoles(200, advisor)},
		// a well-formed decision on an id that does not exist: 404 for the advisor, 403 for everybody else
		rbacRow{Method: "POST", Path: "/api/v1/achievements/" + noSuchID + "/review", Body: `{"decision":"APPROVE"}`, Want: onlyRoles(404, advisor)},
	)
}
