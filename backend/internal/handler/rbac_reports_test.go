package handler

import "sps/internal/auth"

func init() {
	rbacRows = append(rbacRows,
		// the matrix fixture has one student, whose own id the placeholder uuid is not: students get their own
		// document with no studentId; staff without one get 422; a teacher is refused at the door
		rbacRow{Method: "GET", Path: "/api/v1/reports/transcript", Want: map[string]int{
			anon: 401, string(auth.RoleStudent): 200, string(auth.RoleTeacher): 403, string(auth.RoleAdvisor): 422, string(auth.RoleDean): 422,
		}},
		rbacRow{Method: "GET", Path: "/api/v1/reports/portfolio", Want: map[string]int{
			anon: 401, string(auth.RoleStudent): 200, string(auth.RoleTeacher): 403, string(auth.RoleAdvisor): 422, string(auth.RoleDean): 422,
		}},
		rbacRow{Method: "GET", Path: "/api/v1/reports/group/00000000-0000-4000-8000-000000000000", Want: map[string]int{
			anon: 401, string(auth.RoleStudent): 403, string(auth.RoleTeacher): 403, string(auth.RoleAdvisor): 404, string(auth.RoleDean): 404,
		}},
	)
}
