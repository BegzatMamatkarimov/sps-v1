package handler

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

type adminUserBody struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	Role          string `json:"role"`
	IsActive      bool   `json:"isActive"`
	StudentNumber string `json:"studentNumber"`
	Group         struct {
		ID, Name string
	} `json:"group"`
}

func decodeJSON[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("body %s: %v", w.Body.String(), err)
	}
	return v
}

func TestAdminUsersLifecycle(t *testing.T) {
	e := newAuthEnv(t)
	dean := e.login(t, "dean@demo.kz", "demo1234")

	var groupID string
	if err := e.app.DB.QueryRow(t.Context(), `select id from groups limit 1`).Scan(&groupID); err != nil {
		t.Fatal(err)
	}

	// create a student: the one-time password works for sign-in
	w := e.do(t, "POST", "/api/v1/dean/users",
		`{"email":"New.Student@demo.kz","fullName":"New Student","role":"STUDENT","groupId":"`+groupID+`","studentNumber":"S-900"}`, dean)
	if w.Code != 201 {
		t.Fatalf("create: %d %s", w.Code, w.Body.String())
	}
	created := decodeJSON[struct {
		User     adminUserBody `json:"user"`
		Password string        `json:"password"`
	}](t, w)
	if created.User.Email != "new.student@demo.kz" || created.User.Role != "STUDENT" || !created.User.IsActive ||
		created.User.StudentNumber != "S-900" || created.User.Group.ID != groupID || len(created.Password) < 12 {
		t.Fatalf("created %+v", created)
	}
	e.login(t, "new.student@demo.kz", created.Password)

	// duplicate email and duplicate student number
	if w := e.do(t, "POST", "/api/v1/dean/users",
		`{"email":"new.student@demo.kz","fullName":"X","role":"TEACHER"}`, dean); w.Code != 409 {
		t.Fatalf("duplicate email: %d", w.Code)
	}
	if w := e.do(t, "POST", "/api/v1/dean/users",
		`{"email":"other@demo.kz","fullName":"X","role":"STUDENT","groupId":"`+groupID+`","studentNumber":"S-900"}`, dean); w.Code != 409 {
		t.Fatalf("duplicate number: %d", w.Code)
	}
	// the failed attempt left no half-created user behind
	var n int
	if err := e.app.DB.QueryRow(t.Context(), `select count(*) from users where email = 'other@demo.kz'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("leftover user: %d %v", n, err)
	}

	// list with filters
	w = e.do(t, "GET", "/api/v1/dean/users?role=STUDENT&q=new&isActive=true", "", dean)
	list := decodeJSON[struct {
		Items []adminUserBody `json:"items"`
		Total int             `json:"total"`
	}](t, w)
	if w.Code != 200 || list.Total != 1 || len(list.Items) != 1 || list.Items[0].ID != created.User.ID {
		t.Fatalf("list: %d %s", w.Code, w.Body.String())
	}

	// patch: rename, change number, deactivate
	body := `{"email":"new.student@demo.kz","fullName":"Renamed","isActive":false,"groupId":"` + groupID + `","studentNumber":"S-901"}`
	w = e.do(t, "PATCH", "/api/v1/dean/users/"+created.User.ID, body, dean)
	if w.Code != 200 {
		t.Fatalf("patch: %d %s", w.Code, w.Body.String())
	}
	if u := decodeJSON[adminUserBody](t, w); u.IsActive || u.StudentNumber != "S-901" {
		t.Fatalf("patched %+v", u)
	}
	if w := e.do(t, "POST", "/api/v1/auth/login", `{"email":"new.student@demo.kz","password":"`+created.Password+`"}`); w.Code != 401 {
		t.Fatalf("inactive login: %d", w.Code)
	}

	// reset password: the new one works after reactivation, the old one does not
	body = strings.Replace(body, `"isActive":false`, `"isActive":true`, 1)
	if w := e.do(t, "PATCH", "/api/v1/dean/users/"+created.User.ID, body, dean); w.Code != 200 {
		t.Fatalf("reactivate: %d", w.Code)
	}
	w = e.do(t, "POST", "/api/v1/dean/users/"+created.User.ID+"/password", "", dean)
	if w.Code != 200 {
		t.Fatalf("reset: %d %s", w.Code, w.Body.String())
	}
	fresh := decodeJSON[struct{ Password string }](t, w).Password
	if fresh == "" || fresh == created.Password {
		t.Fatal("password not renewed")
	}
	if w := e.do(t, "POST", "/api/v1/auth/login", `{"email":"new.student@demo.kz","password":"`+created.Password+`"}`); w.Code != 401 {
		t.Fatalf("old password still works: %d", w.Code)
	}
	e.login(t, "new.student@demo.kz", fresh)
}

func TestAdminUsersValidation(t *testing.T) {
	e := newAuthEnv(t)
	dean := e.login(t, "dean@demo.kz", "demo1234")
	var groupID string
	if err := e.app.DB.QueryRow(t.Context(), `select id from groups limit 1`).Scan(&groupID); err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct{ body, field string }{
		"student without group":  {`{"email":"a@demo.kz","fullName":"A","role":"STUDENT","studentNumber":"S-1"}`, "groupId"},
		"student without number": {`{"email":"a@demo.kz","fullName":"A","role":"STUDENT","groupId":"` + groupID + `"}`, "studentNumber"},
		"unknown group":          {`{"email":"a@demo.kz","fullName":"A","role":"STUDENT","groupId":"00000000-0000-4000-8000-000000000000","studentNumber":"S-1"}`, "groupId"},
		"teacher with group":     {`{"email":"a@demo.kz","fullName":"A","role":"TEACHER","groupId":"` + groupID + `"}`, "groupId"},
		"bad email":              {`{"email":"nope","fullName":"A","role":"TEACHER"}`, "email"},
		"bad role":               {`{"email":"a@demo.kz","fullName":"A","role":"ROOT"}`, "role"},
		"no name":                {`{"email":"a@demo.kz","role":"TEACHER"}`, "fullName"},
	}
	for name, c := range cases {
		w := e.do(t, "POST", "/api/v1/dean/users", c.body, dean)
		if w.Code != 422 {
			t.Errorf("%s: %d %s", name, w.Code, w.Body.String())
			continue
		}
		if _, ok := decodeErr(t, w).Error.Fields[c.field]; !ok {
			t.Errorf("%s: no field error for %s: %s", name, c.field, w.Body.String())
		}
	}
	for _, q := range []string{"role=ROOT", "isActive=maybe", "page=0", "limit=1000"} {
		if w := e.do(t, "GET", "/api/v1/dean/users?"+q, "", dean); w.Code != 422 {
			t.Errorf("%s: %d", q, w.Code)
		}
	}
}

func TestAdminUsersSelfDeactivationAndRole(t *testing.T) {
	e := newAuthEnv(t)
	dean := e.login(t, "dean@demo.kz", "demo1234")
	var id string
	if err := e.app.DB.QueryRow(t.Context(), `select id from users where email = 'dean@demo.kz'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	w := e.do(t, "PATCH", "/api/v1/dean/users/"+id, `{"email":"dean@demo.kz","fullName":"Dean","isActive":false}`, dean)
	if w.Code != 422 || decodeErr(t, w).Error.Fields["isActive"] == "" {
		t.Fatalf("self deactivation: %d %s", w.Code, w.Body.String())
	}
	// a role in the body is ignored: the field does not exist, so strict decoding refuses it
	w = e.do(t, "PATCH", "/api/v1/dean/users/"+id, `{"email":"dean@demo.kz","fullName":"Dean","isActive":true,"role":"STUDENT"}`, dean)
	if w.Code == 200 {
		var role string
		_ = e.app.DB.QueryRow(t.Context(), `select role from users where id = $1`, id).Scan(&role)
		if role != "DEAN" {
			t.Fatalf("role changed to %s", role)
		}
	}
	if w := e.do(t, "PATCH", "/api/v1/dean/users/not-a-uuid", `{"email":"a@demo.kz","fullName":"A","isActive":true}`, dean); w.Code != 404 {
		t.Fatalf("bad id: %d", w.Code)
	}
}
