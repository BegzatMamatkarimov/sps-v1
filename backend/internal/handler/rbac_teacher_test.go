package handler

import "sps/internal/auth"

func init() {
	teacher := auth.RoleTeacher
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/teacher/offerings", Want: onlyRoles(200, teacher)},
		rbacRow{Method: "GET", Path: "/api/v1/teacher/offerings/" + noSuchID, Want: onlyRoles(404, teacher)},
		rbacRow{Method: "PUT", Path: "/api/v1/teacher/offerings/" + noSuchID + "/grades", Body: `{"items":[{"studentId":"` + noSuchID + `","kind":"RK1","score":50}]}`, Want: onlyRoles(404, teacher)},
		rbacRow{Method: "GET", Path: "/api/v1/teacher/offerings/" + noSuchID + "/attendance", Want: onlyRoles(404, teacher)},
		rbacRow{Method: "PUT", Path: "/api/v1/teacher/offerings/" + noSuchID + "/attendance", Body: `{"date":"2026-11-10","items":[{"studentId":"` + noSuchID + `","status":"PRESENT"}]}`, Want: onlyRoles(404, teacher)},
		rbacRow{Method: "GET", Path: "/api/v1/teacher/at-risk", Want: onlyRoles(200, teacher)},
	)
}
