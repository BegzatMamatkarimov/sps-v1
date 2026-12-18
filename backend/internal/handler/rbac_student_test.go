package handler

import "sps/internal/auth"

func init() {
	student := auth.RoleStudent
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/semesters", Want: allAuthed(401, 200)},
		rbacRow{Method: "GET", Path: "/api/v1/student/summary", Want: onlyRoles(200, student)},
		rbacRow{Method: "GET", Path: "/api/v1/student/grades", Want: onlyRoles(200, student)},
		rbacRow{Method: "GET", Path: "/api/v1/student/gpa-trend", Want: onlyRoles(200, student)},
		rbacRow{Method: "GET", Path: "/api/v1/student/attendance", Want: onlyRoles(200, student)},
		rbacRow{Method: "GET", Path: "/api/v1/student/rating", Want: onlyRoles(200, student)},
	)
}
