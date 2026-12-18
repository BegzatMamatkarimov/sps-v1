package handler

import (
	"encoding/json"
	"net/http"
	"testing"
)

type noticeList struct {
	Items []struct {
		ID      string `json:"id"`
		Kind    string `json:"kind"`
		ReadAt  any    `json:"readAt"`
		Payload struct {
			Title string `json:"title"`
		} `json:"payload"`
	} `json:"items"`
	Total int `json:"total"`
}

type notifyEnv struct {
	*structEnv
	student, teacher *http.Cookie
}

func (n *notifyEnv) call(t *testing.T, c *http.Cookie, method, path string) (int, []byte) {
	t.Helper()
	w := n.authEnv.do(t, method, "/api/v1"+path, "", c)
	return w.Code, w.Body.Bytes()
}

func (n *notifyEnv) give(t *testing.T, email, kind, title string) {
	t.Helper()
	_, err := n.app.DB.Exec(t.Context(), `insert into notifications (user_id, kind, payload, created_at)
		select id, $2::notification_kind, jsonb_build_object('title', $3::text), clock_timestamp() from users where email = $1`, email, kind, title)
	if err != nil {
		t.Fatal(err)
	}
}

func newNotifyEnv(t *testing.T) *notifyEnv {
	t.Helper()
	e, _ := newStructEnv(t)
	return &notifyEnv{structEnv: e, student: e.login(t, "student@demo.kz", "demo1234"), teacher: e.login(t, "teacher@demo.kz", "demo1234")}
}

func TestNotificationsListCountAndPaging(t *testing.T) {
	n := newNotifyEnv(t)
	for _, title := range []string{"first", "second", "third"} {
		n.give(t, "student@demo.kz", "EVENT_CREATED", title)
	}
	n.give(t, "teacher@demo.kz", "RISK_CHANGED", "not for the student")

	code, body := n.call(t, n.student, "GET", "/notifications")
	l := decodeBytes[noticeList](t, body)
	if code != 200 || l.Total != 3 || len(l.Items) != 3 || l.Items[0].Payload.Title != "third" || l.Items[0].Kind != "EVENT_CREATED" {
		t.Fatalf("list: %d %+v", code, l)
	}
	// paging keeps the total and the order
	_, body = n.call(t, n.student, "GET", "/notifications?page=2&limit=2")
	l = decodeBytes[noticeList](t, body)
	if l.Total != 3 || len(l.Items) != 1 || l.Items[0].Payload.Title != "first" {
		t.Errorf("page 2: %+v", l)
	}
	for _, q := range []string{"?page=0", "?limit=101", "?unread=maybe"} {
		if code, _ := n.call(t, n.student, "GET", "/notifications"+q); code != 422 {
			t.Errorf("%s: %d", q, code)
		}
	}
	_, body = n.call(t, n.student, "GET", "/notifications/unread-count")
	if c := decodeBytes[struct{ Count int }](t, body); c.Count != 3 {
		t.Errorf("student count %d", c.Count)
	}
	_, body = n.call(t, n.teacher, "GET", "/notifications/unread-count")
	if c := decodeBytes[struct{ Count int }](t, body); c.Count != 1 {
		t.Errorf("teacher count %d", c.Count)
	}
}

func TestNotificationsReadOwnOnly(t *testing.T) {
	n := newNotifyEnv(t)
	n.give(t, "student@demo.kz", "EVENT_CREATED", "a")
	n.give(t, "student@demo.kz", "EVENT_CREATED", "b")
	n.give(t, "teacher@demo.kz", "EVENT_CREATED", "t")
	_, body := n.call(t, n.student, "GET", "/notifications")
	mine := decodeBytes[noticeList](t, body).Items
	_, body = n.call(t, n.teacher, "GET", "/notifications")
	theirs := decodeBytes[noticeList](t, body).Items

	// a foreign notice answers 404 and stays unread
	if code, _ := n.call(t, n.student, "POST", "/notifications/"+theirs[0].ID+"/read"); code != 404 {
		t.Fatalf("a foreign notice: %d", code)
	}
	if _, body := n.call(t, n.teacher, "GET", "/notifications/unread-count"); decodeBytes[struct{ Count int }](t, body).Count != 1 {
		t.Error("the foreign read changed the owner's count")
	}
	// reading one is idempotent and keeps the first read time
	if code, _ := n.call(t, n.student, "POST", "/notifications/"+mine[0].ID+"/read"); code != 204 {
		t.Fatalf("read: %d", code)
	}
	var first string
	_ = n.app.DB.QueryRow(t.Context(), "select read_at::text from notifications where id = $1", mine[0].ID).Scan(&first)
	if code, _ := n.call(t, n.student, "POST", "/notifications/"+mine[0].ID+"/read"); code != 204 {
		t.Fatalf("read again: %d", code)
	}
	var again string
	_ = n.app.DB.QueryRow(t.Context(), "select read_at::text from notifications where id = $1", mine[0].ID).Scan(&again)
	if first == "" || first != again {
		t.Errorf("read time changed: %q -> %q", first, again)
	}
	_, body = n.call(t, n.student, "GET", "/notifications?unread=true")
	if l := decodeBytes[noticeList](t, body); l.Total != 1 || len(l.Items) != 1 {
		t.Errorf("unread filter: %+v", l)
	}
	// read-all touches only the caller's rows
	if code, _ := n.call(t, n.student, "POST", "/notifications/read-all"); code != 204 {
		t.Fatalf("read-all: %d", code)
	}
	if _, body := n.call(t, n.student, "GET", "/notifications/unread-count"); decodeBytes[struct{ Count int }](t, body).Count != 0 {
		t.Error("read-all left unread notices")
	}
	if _, body := n.call(t, n.teacher, "GET", "/notifications/unread-count"); decodeBytes[struct{ Count int }](t, body).Count != 1 {
		t.Error("read-all touched another user")
	}
	if code, _ := n.call(t, n.student, "POST", "/notifications/not-a-uuid/read"); code != 404 {
		t.Errorf("a malformed id: %d", code)
	}
}

func TestNotificationsGoWithTheirUser(t *testing.T) {
	n := newNotifyEnv(t)
	n.give(t, "teacher@demo.kz", "RISK_CHANGED", "x")
	if _, err := n.app.DB.Exec(t.Context(), "delete from users where email = 'teacher@demo.kz'"); err != nil {
		t.Skip("the teacher is referenced elsewhere: " + err.Error())
	}
	var left int
	_ = n.app.DB.QueryRow(t.Context(), "select count(*) from notifications").Scan(&left)
	if left != 0 {
		t.Errorf("%d notices outlived their user", left)
	}
}

func decodeBytes[T any](t *testing.T, b []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("body %s: %v", b, err)
	}
	return v
}
