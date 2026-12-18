package domain

import "testing"

func TestPointsFor(t *testing.T) {
	table := NewPointsTable()
	for _, typ := range []string{"HACKATHON", "OLYMPIAD", "CERTIFICATE", "PUBLICATION", "SPORT"} {
		table.Set(typ, "PARTICIPANT", 5)
		table.Set(typ, "FINALIST", 10)
		table.Set(typ, "PRIZE", 20)
		table.Set(typ, "WINNER", 30)
	}
	want := map[string]int{"PARTICIPANT": 5, "FINALIST": 10, "PRIZE": 20, "WINNER": 30}
	for _, typ := range []string{"HACKATHON", "OLYMPIAD", "CERTIFICATE", "PUBLICATION", "SPORT"} {
		for level, pts := range want {
			if got, ok := PointsFor(table, typ, level); !ok || got != pts {
				t.Errorf("%s/%s: got %d (ok=%v), want %d", typ, level, got, ok, pts)
			}
		}
	}
	if _, ok := PointsFor(table, "HACKATHON", "LEGEND"); ok {
		t.Error("an unknown level has no points")
	}
	if _, ok := PointsFor(nil, "SPORT", "WINNER"); ok {
		t.Error("a nil table has no points")
	}
	// the table drives the numbers: a different table gives different points
	custom := NewPointsTable()
	custom.Set("SPORT", "WINNER", 99)
	if got, _ := PointsFor(custom, "SPORT", "WINNER"); got != 99 {
		t.Errorf("custom table: %d", got)
	}
}
