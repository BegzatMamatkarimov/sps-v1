package handler

import (
	"context"
	"testing"

	"sps/internal/testutil"
)

type riskBody struct {
	Risk struct {
		Level       string   `json:"level"`
		Score       int      `json:"score"`
		Reasons     []string `json:"reasons"`
		Method      string   `json:"method"`
		Probability *float64 `json:"probability"`
	} `json:"risk"`
}

func setSetting(t *testing.T, app *testutil.App, key, json string) {
	t.Helper()
	if _, err := app.DB.Exec(context.Background(), `update settings set value = $2::jsonb where key = $1`, key, json); err != nil {
		t.Fatal(err)
	}
}

func TestRiskMethodSwitch(t *testing.T) {
	app, router, student := fullSeed(t)

	// default: the rules, no probability
	var s riskBody
	getJSON(t, router, "/api/v1/student/summary", student, &s)
	if s.Risk.Method != "RULES" || s.Risk.Probability != nil || s.Risk.Level != "MEDIUM" || s.Risk.Score != 3 {
		t.Fatalf("rules: %+v", s.Risk)
	}

	// ML: a probability appears, the factual rule codes stay, the level follows the cut-offs
	setSetting(t, app, "risk_method", `"ML"`)
	setSetting(t, app, "risk_ml", `{"medium":0.01,"high":0.99}`)
	getJSON(t, router, "/api/v1/student/summary", student, &s)
	if s.Risk.Method != "ML" || s.Risk.Probability == nil {
		t.Fatalf("ml: %+v", s.Risk)
	}
	if s.Risk.Score != 3 || len(s.Risk.Reasons) != 2 || s.Risk.Reasons[0] != "ATTENDANCE_WARNING" {
		t.Errorf("score and reasons stay the rules' facts: %+v", s.Risk)
	}
	p := *s.Risk.Probability
	if p <= 0 || p >= 1 {
		t.Fatalf("probability %v", p)
	}

	// level boundaries: exactly at the cut-off the higher level applies
	cases := []struct {
		medium, high float64
		want         string
	}{
		{p + 0.005, p + 0.01, "LOW"},
		{p, p + 0.01, "MEDIUM"},
		{p - 0.02, p, "HIGH"},
	}
	for _, c := range cases {
		if c.medium <= 0 || c.high >= 1 {
			t.Fatalf("p=%.4f is too close to 0 or 1 to place a cut-off around it: pick another student or case", p)
		}
		setSetting(t, app, "risk_ml", `{"medium":`+ftoa(c.medium)+`,"high":`+ftoa(c.high)+`}`)
		getJSON(t, router, "/api/v1/student/summary", student, &s)
		if s.Risk.Level != c.want {
			t.Errorf("p=%.4f medium=%.4f high=%.4f: level %s, want %s", p, c.medium, c.high, s.Risk.Level, c.want)
		}
	}

	// back to the rules: the answer is the same as at the start
	setSetting(t, app, "risk_method", `"RULES"`)
	s = riskBody{} // a decoded field that is absent must not keep the earlier value
	getJSON(t, router, "/api/v1/student/summary", student, &s)
	if s.Risk.Method != "RULES" || s.Risk.Level != "MEDIUM" || s.Risk.Probability != nil {
		t.Errorf("back to rules: %+v", s.Risk)
	}
}

func TestRiskMethodAppliesToStaffViews(t *testing.T) {
	app, router, _ := fullSeed(t)
	dean := testutil.CookieFor(t, app, "dean@demo.kz")
	setSetting(t, app, "risk_method", `"ML"`)
	var list struct {
		Items []struct {
			Risk struct {
				Method      string   `json:"method"`
				Probability *float64 `json:"probability"`
			} `json:"risk"`
		} `json:"items"`
	}
	if w := getJSON(t, router, "/api/v1/dean/students?limit=100", dean, &list); w.Code != 200 || len(list.Items) == 0 {
		t.Fatalf("dean list: %d", w.Code)
	}
	for _, it := range list.Items {
		if it.Risk.Method != "ML" || it.Risk.Probability == nil {
			t.Fatalf("every student must carry the model's answer: %+v", it.Risk)
		}
	}
}

func TestRiskSettingsValidation(t *testing.T) {
	_, do := newStructEnv(t)
	for name, c := range map[string]struct{ key, body string }{
		"unknown method": {"risk_method", `{"value":"MAGIC"}`},
		"number method":  {"risk_method", `{"value":{"a":1}}`},
		"medium>=high":   {"risk_ml", `{"value":{"medium":0.7,"high":0.6}}`},
		"out of range":   {"risk_ml", `{"value":{"medium":0,"high":0.6}}`},
		"limit zero":     {"recommend", `{"value":{"strong_min":80,"limit":0}}`},
		"string number":  {"risk", `{"value":"x"}`},
	} {
		if w := do("PUT", "/dean/settings/"+c.key, c.body); w.Code != 422 {
			t.Errorf("%s: %d %s", name, w.Code, w.Body.String())
		}
	}
	for key, body := range map[string]string{
		"risk_method": `{"value":"ML"}`,
		"risk_ml":     `{"value":{"medium":0.3,"high":0.7}}`,
		"recommend":   `{"value":{"strong_min":75,"limit":3}}`,
	} {
		if w := do("PUT", "/dean/settings/"+key, body); w.Code != 200 {
			t.Errorf("put %s: %d %s", key, w.Code, w.Body.String())
		}
	}
	if w := do("PUT", "/dean/settings/nope", `{"value":"x"}`); w.Code != 404 {
		t.Errorf("unknown key: %d", w.Code)
	}
}

func TestRiskModelAndCompare(t *testing.T) {
	app, router, _ := fullSeed(t)
	dean := testutil.CookieFor(t, app, "dean@demo.kz")

	var m struct {
		Method  string `json:"method"`
		Cutoffs struct{ Medium, High float64 }
		Data    struct {
			Source string `json:"source"`
			TestN  int    `json:"testN"`
		} `json:"data"`
		Coefficients []struct {
			Feature string  `json:"feature"`
			Weight  float64 `json:"weight"`
		} `json:"coefficients"`
		Metrics struct {
			ML, Rules struct {
				AUC float64                      `json:"auc"`
				ROC []struct{ FPR, TPR float64 } `json:"roc"`
			}
		} `json:"metrics"`
	}
	if w := getJSON(t, router, "/api/v1/dean/risk-model", dean, &m); w.Code != 200 {
		t.Fatalf("model: %d %s", w.Code, w.Body.String())
	}
	if m.Method != "RULES" || m.Cutoffs.Medium != 0.35 || m.Cutoffs.High != 0.65 || m.Data.Source != "synthetic" ||
		len(m.Coefficients) != 7 || m.Metrics.ML.AUC <= m.Metrics.Rules.AUC || len(m.Metrics.ML.ROC) < 10 {
		t.Errorf("model answer %+v", m)
	}

	var c struct {
		Levels []string  `json:"levels"`
		Matrix [3][3]int `json:"matrix"`
		Total  int       `json:"total"`
		Agree  int       `json:"agree"`
		Items  []struct {
			StudentID string `json:"studentId"`
			Rules     struct {
				Level string `json:"level"`
			} `json:"rules"`
			ML struct {
				Level       string   `json:"level"`
				Probability *float64 `json:"probability"`
			} `json:"ml"`
		} `json:"disagreements"`
	}
	if w := getJSON(t, router, "/api/v1/dean/risk-compare", dean, &c); w.Code != 200 {
		t.Fatalf("compare: %d %s", w.Code, w.Body.String())
	}
	sum, diag := 0, 0
	for i := range c.Matrix {
		for j := range c.Matrix[i] {
			sum += c.Matrix[i][j]
			if i == j {
				diag += c.Matrix[i][j]
			}
		}
	}
	if c.Total != 60 || sum != 60 || diag != c.Agree || len(c.Levels) != 3 {
		t.Fatalf("matrix %+v total %d agree %d", c.Matrix, c.Total, c.Agree)
	}
	if len(c.Items) != min(60-c.Agree, 50) {
		t.Errorf("%d disagreements for %d students that differ", len(c.Items), 60-c.Agree)
	}
	for _, it := range c.Items {
		if it.Rules.Level == it.ML.Level || it.ML.Probability == nil {
			t.Fatalf("a disagreement must differ and carry the probability: %+v", it)
		}
	}
	// the comparison works whatever the active method is, and does not change it
	setSetting(t, app, "risk_method", `"ML"`)
	var c2 struct{ Matrix [3][3]int }
	getJSON(t, router, "/api/v1/dean/risk-compare", dean, &c2)
	if c2.Matrix != c.Matrix {
		t.Errorf("the matrix must not depend on the active method: %v vs %v", c2.Matrix, c.Matrix)
	}
}

func TestRecommendedEventsForTheGoldenStudent(t *testing.T) {
	_, router, student := fullSeed(t)
	var out struct {
		Items []struct {
			Event   struct{ Title string } `json:"event"`
			Score   float64                `json:"score"`
			Matched []string               `json:"matched"`
		} `json:"items"`
	}
	if w := getJSON(t, router, "/api/v1/student/events/recommended", student, &out); w.Code != 200 {
		t.Fatalf("recommended: %d %s", w.Code, w.Body.String())
	}
	// Strong subjects (total >= 80): Algorithms 85 and Web Development 97. Upcoming events whose tags meet
	// theirs: two hackathons at 1.94, the olympiad at 1.70, the AI sprint at 0.97.
	want := []struct {
		title string
		score float64
	}{{"Steppe Hack 2027", 1.94}, {"Altyn Code Student Cup", 1.94}, {"Open Programming Olympiad of Universities", 1.7}, {"Qazaq AI Sprint", 0.97}}
	if len(out.Items) != len(want) {
		t.Fatalf("%d items: %+v", len(out.Items), out.Items)
	}
	for i, w := range want {
		if out.Items[i].Event.Title != w.title || out.Items[i].Score != w.score || len(out.Items[i].Matched) == 0 {
			t.Errorf("item %d: %+v, want %v", i, out.Items[i], w)
		}
	}
}
