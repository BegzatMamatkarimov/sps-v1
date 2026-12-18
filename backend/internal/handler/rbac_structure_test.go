package handler

import "sps/internal/auth"

func init() {
	dean := auth.RoleDean
	rbacRows = append(rbacRows,
		rbacRow{Method: "POST", Path: "/api/v1/dean/groups", Body: `{}`, Want: onlyRoles(422, dean)},
		rbacRow{Method: "PATCH", Path: "/api/v1/dean/groups/" + noSuchID, Body: `{}`, Want: onlyRoles(422, dean)},
		rbacRow{Method: "DELETE", Path: "/api/v1/dean/groups/" + noSuchID, Want: onlyRoles(404, dean)},
		rbacRow{Method: "GET", Path: "/api/v1/dean/subjects", Want: onlyRoles(200, dean)},
		rbacRow{Method: "POST", Path: "/api/v1/dean/subjects", Body: `{}`, Want: onlyRoles(422, dean)},
		rbacRow{Method: "PATCH", Path: "/api/v1/dean/subjects/" + noSuchID, Body: `{}`, Want: onlyRoles(422, dean)},
		rbacRow{Method: "DELETE", Path: "/api/v1/dean/subjects/" + noSuchID, Want: onlyRoles(404, dean)},
		rbacRow{Method: "POST", Path: "/api/v1/dean/semesters", Body: `{}`, Want: onlyRoles(422, dean)},
		rbacRow{Method: "PATCH", Path: "/api/v1/dean/semesters/" + noSuchID, Body: `{}`, Want: onlyRoles(422, dean)},
		rbacRow{Method: "DELETE", Path: "/api/v1/dean/semesters/" + noSuchID, Want: onlyRoles(404, dean)},
	)
}

func init() {
	dean := auth.RoleDean
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/dean/offerings", Want: onlyRoles(200, dean)},
		rbacRow{Method: "POST", Path: "/api/v1/dean/offerings", Body: `{}`, Want: onlyRoles(422, dean)},
		rbacRow{Method: "PATCH", Path: "/api/v1/dean/offerings/" + noSuchID, Body: `{}`, Want: onlyRoles(422, dean)},
		rbacRow{Method: "DELETE", Path: "/api/v1/dean/offerings/" + noSuchID, Want: onlyRoles(404, dean)},
	)
}
