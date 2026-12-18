package ai

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"sps/internal/auth"
	"sps/internal/seed"
	"sps/internal/service"
	"sps/internal/testutil"
)

func services(app *testutil.App) Services {
	p := service.NewPerformance(storeQueries(app))
	ev := service.NewEvents(storeQueries(app), time.Now)
	return Services{Performance: p, Achievements: service.NewAchievements(app.DB), Events: ev, Recommender: service.NewRecommender(storeQueries(app), p, ev)}
}

// goldenActor seeds the demo data and returns the registry with the golden student as actor.
func goldenActor(t *testing.T) (*Registry, auth.Actor, *testutil.App) {
	t.Helper()
	app := testutil.NewApp(t)
	if err := seed.Run(context.Background(), app.DB); err != nil {
		t.Fatal(err)
	}
	return DefaultRegistry(services(app)), actorByEmail(t, app, "student@demo.kz", auth.RoleStudent), app
}

func call(t *testing.T, r *Registry, a auth.Actor, name, args string, dst any) Result {
	t.Helper()
	res := r.Call(context.Background(), a, name, args)
	if dst != nil && !res.IsError {
		if err := json.Unmarshal([]byte(res.Content), dst); err != nil {
			t.Fatalf("%s result %s: %v", name, res.Content, err)
		}
	}
	return res
}

func TestStudentToolsOnGoldenData(t *testing.T) {
	r, a, _ := goldenActor(t)

	t.Run("performance", func(t *testing.T) {
		var out performanceResult
		call(t, r, a, "get_my_performance", "", &out)
		if out.GPA == nil || *out.GPA != 2.68 || out.CreditsEarned != 12 {
			t.Fatalf("gpa=%v credits=%d", out.GPA, out.CreditsEarned)
		}
		if out.AttendancePercent == nil || *out.AttendancePercent < 78.9 || *out.AttendancePercent > 79.1 {
			t.Fatalf("attendance = %v", out.AttendancePercent)
		}
		if len(out.Semesters) != 1 || !out.Semesters[0].Current || len(out.Semesters[0].Subjects) == 0 {
			t.Fatalf("semesters = %+v", out.Semesters)
		}
		sub := out.Semesters[0].Subjects[0]
		if sub.Subject == "" || sub.Attendance == nil {
			t.Fatalf("subject = %+v", sub)
		}
		var all performanceResult
		call(t, r, a, "get_my_performance", `{"semester":"all"}`, &all)
		if len(all.Semesters) < 2 {
			t.Fatalf("all semesters: %d", len(all.Semesters))
		}
	})

	t.Run("risk", func(t *testing.T) {
		var out riskResult
		call(t, r, a, "get_my_risk", "", &out)
		if out.Level != "MEDIUM" || out.Score != 3 || len(out.Reasons) != 2 {
			t.Fatalf("risk = %+v", out)
		}
	})

	t.Run("achievements", func(t *testing.T) {
		var out achievementsResult
		call(t, r, a, "get_my_achievements", "", &out)
		if out.TotalPoints != 30 || out.Count != len(out.Items) || out.Count == 0 {
			t.Fatalf("achievements = %+v", out)
		}
		statuses := map[string]bool{}
		for _, x := range out.Items {
			statuses[x.Status] = true
		}
		if !statuses["APPROVED"] || !statuses["PENDING"] {
			t.Fatalf("statuses = %v", statuses)
		}
	})

	t.Run("rating", func(t *testing.T) {
		var out ratingResult
		call(t, r, a, "get_my_rating", "", &out)
		if out.Scope != "group" || out.GPA.Of != 20 || out.GPAPlus.Of != 20 || out.GPA.Place < 1 || out.GPA.Place > 20 {
			t.Fatalf("group rating = %+v", out)
		}
		if (out.GPA.Place == 1) != (out.GPA.GapToNextPlace == nil) {
			t.Fatalf("gap must be absent exactly for the first place: %+v", out.GPA)
		}
		var course ratingResult
		call(t, r, a, "get_my_rating", `{"scope":"course"}`, &course)
		if course.Scope != "course" || course.GPA.Of != 40 {
			t.Fatalf("course rating = %+v", course)
		}
	})

	t.Run("recommended events", func(t *testing.T) {
		var out struct {
			Count int `json:"count"`
			Items []struct {
				Title   string   `json:"title"`
				Matched []string `json:"matched"`
				Score   float64  `json:"score"`
			} `json:"items"`
		}
		call(t, r, a, "recommend_events", `{}`, &out)
		if out.Count == 0 || out.Items[0].Score <= 0 || len(out.Items[0].Matched) == 0 {
			t.Fatalf("recommended = %+v", out)
		}
		for i := 1; i < len(out.Items); i++ {
			if out.Items[i].Score > out.Items[i-1].Score {
				t.Fatalf("not sorted by score: %+v", out.Items)
			}
		}
	})

	t.Run("events", func(t *testing.T) {
		var out eventsResult
		call(t, r, a, "list_events", `{"type":"HACKATHON"}`, &out)
		if out.Count == 0 || len(out.Items) > MaxListItems {
			t.Fatalf("events = %+v", out)
		}
		for _, e := range out.Items {
			if e.Type != "HACKATHON" || e.Title == "" {
				t.Fatalf("event = %+v", e)
			}
		}
	})
}

func TestToolArgumentsAreValidated(t *testing.T) {
	r, a, _ := goldenActor(t)
	for _, tc := range []struct{ tool, args string }{
		{"get_my_rating", `{"scope":"universe"}`},
		{"get_my_performance", `{"semester":"next"}`},
		{"list_events", `{"when":"someday"}`},
		{"list_events", `{"type":"PARTY"}`},
		{"get_my_rating", `{"scope":5}`},
		{"get_my_risk", `{broken`},
	} {
		res := call(t, r, a, tc.tool, tc.args, nil)
		if !res.IsError || !strings.Contains(res.Content, `"error"`) {
			t.Fatalf("%s %s: expected an error result, got %s", tc.tool, tc.args, res.Content)
		}
	}
	// unknown fields (an invented studentId) are ignored, not an error
	if res := call(t, r, a, "get_my_risk", `{"studentId":"x"}`, nil); res.IsError {
		t.Fatalf("extra argument must be ignored: %s", res.Content)
	}
}

func TestRegistryScopesToolsByRole(t *testing.T) {
	app := testutil.NewApp(t)
	r := DefaultRegistry(services(app))
	names := func(role auth.Role) []string {
		var out []string
		for _, s := range r.Specs(role) {
			out = append(out, s.Name)
		}
		return out
	}
	if got := names(auth.RoleStudent); len(got) != 6 || got[0] != "get_my_performance" {
		t.Fatalf("student tools = %v", got)
	}
	for _, role := range []auth.Role{auth.RoleAdvisor, auth.RoleDean} {
		if got := names(role); len(got) != 0 {
			t.Fatalf("%s must have no tools, got %v", role, got)
		}
	}
	// a tool outside the role is "unknown", for the model there is no difference
	res := r.Call(context.Background(), auth.Actor{UserID: "x", Role: auth.RoleDean}, "get_my_risk", "{}")
	if !res.IsError || !strings.Contains(res.Content, "unknown tool") {
		t.Fatalf("res = %+v", res)
	}
}

func TestToolsOnAStudentWithoutData(t *testing.T) {
	app := testutil.NewApp(t)
	m := testutil.SeedMinimal(t, app)
	r := DefaultRegistry(services(app))
	a := auth.Actor{UserID: m.StudentID, Role: auth.RoleStudent}
	var perf performanceResult
	call(t, r, a, "get_my_performance", "", &perf)
	if perf.GPA != nil {
		t.Fatalf("gpa must be null without completed semesters: %v", *perf.GPA)
	}
	var ach achievementsResult
	if res := call(t, r, a, "get_my_achievements", "", &ach); res.IsError || ach.Count != 0 || ach.Items == nil {
		t.Fatalf("res=%s", res.Content)
	}
	if res := call(t, r, a, "get_my_risk", "", nil); res.IsError {
		t.Fatalf("risk: %s", res.Content)
	}
	if res := call(t, r, a, "list_events", "", nil); res.IsError {
		t.Fatalf("events: %s", res.Content)
	}
}

func TestListsAreCapped(t *testing.T) {
	items := make([]int, 45)
	shown, total := capList(items)
	if len(shown) != MaxListItems || total != 45 {
		t.Fatalf("shown=%d total=%d", len(shown), total)
	}
}
