package handler

import "sps/internal/auth"

func init() {
	chat := []auth.Role{auth.RoleStudent, auth.RoleTeacher}
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/ai/sessions", Want: onlyRoles(200, chat...)},
		rbacRow{Method: "POST", Path: "/api/v1/ai/sessions", Body: `{}`, Want: onlyRoles(201, chat...)},
		rbacRow{Method: "GET", Path: "/api/v1/ai/sessions/" + noSuchID, Want: onlyRoles(404, chat...)},
		rbacRow{Method: "DELETE", Path: "/api/v1/ai/sessions/" + noSuchID, Want: onlyRoles(404, chat...)},
		rbacRow{Method: "POST", Path: "/api/v1/ai/sessions/" + noSuchID + "/messages", Body: `{"content":"hi"}`, Want: onlyRoles(404, chat...)},
	)
}
