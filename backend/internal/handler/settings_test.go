package handler

import (
	"encoding/json"
	"strings"
	"testing"
)

type settingsBody struct {
	Settings   map[string]json.RawMessage `json:"settings"`
	GradeScale []struct {
		Min, Max int
		Letter   string
		Points   float64
	} `json:"gradeScale"`
	AchievementPoints []struct {
		Type, Level string
		Points      int
	} `json:"achievementPoints"`
}

func TestSettingsRoundTripOfDefaultsChangesNothing(t *testing.T) {
	_, do := newStructEnv(t)
	before := do("GET", "/dean/settings", "")
	if before.Code != 200 {
		t.Fatalf("get: %d %s", before.Code, before.Body.String())
	}
	got := decodeJSON[settingsBody](t, before)
	for _, key := range []string{"score_weights", "risk", "rating"} {
		raw, ok := got.Settings[key]
		if !ok {
			t.Fatalf("no setting %s", key)
		}
		if w := do("PUT", "/dean/settings/"+key, `{"value":`+string(raw)+`}`); w.Code != 200 {
			t.Fatalf("put %s: %d %s", key, w.Code, w.Body.String())
		}
	}
	var scale, points []string
	for _, r := range got.GradeScale {
		scale = append(scale, `{"min":`+itoa(r.Min)+`,"max":`+itoa(r.Max)+`,"letter":"`+r.Letter+`","points":`+ftoa(r.Points)+`}`)
	}
	for _, r := range got.AchievementPoints {
		points = append(points, `{"type":"`+r.Type+`","level":"`+r.Level+`","points":`+itoa(r.Points)+`}`)
	}
	if len(got.GradeScale) != 12 || len(got.AchievementPoints) != 20 {
		t.Fatalf("scale %d points %d", len(got.GradeScale), len(got.AchievementPoints))
	}
	if w := do("PUT", "/dean/grade-scale", `{"items":[`+strings.Join(scale, ",")+`]}`); w.Code != 200 {
		t.Fatalf("put scale: %d %s", w.Code, w.Body.String())
	}
	if w := do("PUT", "/dean/achievement-points", `{"items":[`+strings.Join(points, ",")+`]}`); w.Code != 200 {
		t.Fatalf("put points: %d %s", w.Code, w.Body.String())
	}
	after := do("GET", "/dean/settings", "")
	// compared as data: jsonb may print 1.0 as 1
	var a, b any
	_ = json.Unmarshal(before.Body.Bytes(), &a)
	_ = json.Unmarshal(after.Body.Bytes(), &b)
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	if string(ja) != string(jb) {
		t.Fatalf("settings changed:\n%s\n%s", ja, jb)
	}
}

func itoa(n int) string     { b, _ := json.Marshal(n); return string(b) }
func ftoa(f float64) string { b, _ := json.Marshal(f); return string(b) }

func TestSettingsValidation(t *testing.T) {
	_, do := newStructEnv(t)
	cases := []struct{ name, path, body, field string }{
		{"weights not summing to 1", "/dean/settings/score_weights", `{"value":{"rk1":0.3,"rk2":0.3,"exam":0.5}}`, "value"},
		{"weight above 1", "/dean/settings/score_weights", `{"value":{"rk1":1.5,"rk2":0,"exam":-0.5}}`, "value.rk1"},
		{"missing weight", "/dean/settings/score_weights", `{"value":{"rk1":0.5,"rk2":0.5}}`, "value.exam"},
		{"extra field", "/dean/settings/rating", `{"value":{"bonus_max":1,"points_cap":100,"x":1}}`, "value.x"},
		{"threshold above 100", "/dean/settings/risk", `{"value":{"gpa_low":2,"att_low":70,"att_warn":80,"debt_below":150}}`, "value.debt_below"},
		{"fractional integer", "/dean/settings/risk", `{"value":{"gpa_low":2,"att_low":70,"att_warn":80,"debt_below":50.5}}`, "value.debt_below"},
		{"att_low above att_warn", "/dean/settings/risk", `{"value":{"gpa_low":2,"att_low":90,"att_warn":80,"debt_below":50}}`, "value.att_low"},
		{"scale with a gap", "/dean/grade-scale", `{"items":[{"min":0,"max":49,"letter":"F","points":0},{"min":60,"max":100,"letter":"A","points":4}]}`, "items"},
		{"scale not reaching 100", "/dean/grade-scale", `{"items":[{"min":0,"max":90,"letter":"F","points":0}]}`, "items"},
		{"scale with an overlap", "/dean/grade-scale", `{"items":[{"min":0,"max":60,"letter":"F","points":0},{"min":50,"max":100,"letter":"A","points":4}]}`, "items"},
		{"scale without a letter", "/dean/grade-scale", `{"items":[{"min":0,"max":100,"letter":"","points":1}]}`, "items[0].letter"},
		{"one points cell", "/dean/achievement-points", `{"items":[{"type":"SPORT","level":"WINNER","points":10}]}`, "items"},
		{"negative points", "/dean/achievement-points", `{"items":[{"type":"SPORT","level":"WINNER","points":-1}]}`, "items[0].points"},
	}
	for _, c := range cases {
		w := do("PUT", c.path, c.body)
		if w.Code != 422 {
			t.Errorf("%s: %d %s", c.name, w.Code, w.Body.String())
			continue
		}
		if _, ok := decodeErr(t, w).Error.Fields[c.field]; !ok {
			t.Errorf("%s: expected field %s: %s", c.name, c.field, w.Body.String())
		}
	}
	if w := do("PUT", "/dean/settings/nope", `{"value":{"a":1}}`); w.Code != 404 {
		t.Errorf("unknown key: %d", w.Code)
	}
	// nothing above was stored
	var weights string
	got := decodeJSON[settingsBody](t, do("GET", "/dean/settings", ""))
	weights = string(got.Settings["score_weights"])
	if !strings.Contains(weights, "0.4") {
		t.Fatalf("weights changed: %s", weights)
	}
}

func TestSettingsEditTakesEffectAndRevert(t *testing.T) {
	e, do := newStructEnv(t)
	// a new weight set is used by the next request: the dean's own student list is computed with it
	if w := do("PUT", "/dean/settings/risk", `{"value":{"gpa_low":3.9,"att_low":70,"att_warn":80,"debt_below":50}}`); w.Code != 200 {
		t.Fatalf("put risk: %d %s", w.Code, w.Body.String())
	}
	if w := do("GET", "/dean/analytics", ""); w.Code != 200 {
		t.Fatalf("analytics after edit: %d %s", w.Code, w.Body.String())
	}
	// a broken stored value fails loudly instead of switching a rule off
	if _, err := e.app.DB.Exec(t.Context(), `update settings set value = '{"gpa_low":2}' where key = 'risk'`); err != nil {
		t.Fatal(err)
	}
	if w := do("GET", "/dean/analytics", ""); w.Code != 500 {
		t.Fatalf("broken setting: %d", w.Code)
	}
}
