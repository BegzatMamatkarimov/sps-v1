package handler

import "sps/internal/auth"

func init() {
	dean := auth.RoleDean
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/events", Want: allAuthed(401, 200)},
		rbacRow{Method: "GET", Path: "/api/v1/events/" + noSuchID, Want: allAuthed(401, 404)},
		rbacRow{Method: "POST", Path: "/api/v1/events", Body: `{}`, Want: onlyRoles(422, dean)},
		rbacRow{Method: "PATCH", Path: "/api/v1/events/" + noSuchID, Body: `{}`, Want: onlyRoles(422, dean)},
		rbacRow{Method: "DELETE", Path: "/api/v1/events/" + noSuchID, Want: onlyRoles(404, dean)},
	)
}
