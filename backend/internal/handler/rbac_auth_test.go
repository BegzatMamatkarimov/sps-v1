package handler

func init() {
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/health", Want: allAuthed(200, 200)},
		rbacRow{Method: "GET", Path: "/api/v1/me", Want: allAuthed(401, 200)},
		rbacRow{Method: "PATCH", Path: "/api/v1/me", Body: `{"locale":"ru"}`, Want: allAuthed(401, 200)},
		// the body is invalid on purpose (wrong current password): it must be reached only when signed in
		rbacRow{Method: "POST", Path: "/api/v1/me/password", Body: `{"currentPassword":"nope","newPassword":"newpass123"}`, Want: allAuthed(401, 422)},
		rbacRow{Method: "POST", Path: "/api/v1/auth/logout", Want: allAuthed(401, 204)},
		// public: bad credentials give 401 for everybody, whatever cookie they carry
		rbacRow{Method: "POST", Path: "/api/v1/auth/login", Body: `{"email":"nobody@demo.kz","password":"nope"}`, Want: allAuthed(401, 401)},
	)
}
