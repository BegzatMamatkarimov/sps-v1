package handler

import "sps/internal/auth"

func init() {
	dean := auth.RoleDean
	rbacRows = append(rbacRows,
		rbacRow{Method: "GET", Path: "/api/v1/dean/risk-model", Want: onlyRoles(200, dean)},
		rbacRow{Method: "GET", Path: "/api/v1/dean/risk-compare", Want: onlyRoles(200, dean)},
	)
}
