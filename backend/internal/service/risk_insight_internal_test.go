package service

import (
	"encoding/json"
	"strings"
	"testing"

	"sps/internal/domain"
)

// A LOW student has a rules score of 0; the field must still be present (docs/api.md: rules:{level,score}).
func TestLevelAnswerKeepsZeroScore(t *testing.T) {
	zero := 0
	b, err := json.Marshal(LevelAnswer{Level: domain.RiskLow, Score: &zero})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"score":0`) {
		t.Errorf("score missing in %s", b)
	}
	b, _ = json.Marshal(LevelAnswer{Level: domain.RiskLow})
	if strings.Contains(string(b), "score") {
		t.Errorf("the ML side must not carry a score: %s", b)
	}
}
