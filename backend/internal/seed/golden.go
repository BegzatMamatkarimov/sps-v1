package seed

// The golden student (student@demo.kz) is hand-written, not random: docs/testing.md#golden.
// seed_study_test.go asserts exactly these rows.

type goldenGrades struct{ rk1, rk2, exam float64 }

// Previous semester, by subject code. Totals with weights 0.3/0.3/0.4: 85, 68, 97, 48 → GPA 2.68.
var goldenPrev = map[string]goldenGrades{
	"ALG": {90, 85, 82},
	"DB":  {70, 76, 60},
	"WEB": {96, 100, 95},
	"DM":  {50, 56, 40},
}

// Current semester: RK1 only.
var goldenCurrRK1 = map[string]float64{"OS": 78, "NET": 84, "SE": 71, "STAT": 66}

// Current-semester attendance per subject, one letter per session (10 sessions each):
// P present, L late, A absent, E excused. Totals: 28 present, 2 late, 8 absent, 2 excused → 30/38 = 79%.
var goldenCurrAttendance = map[string]string{
	"OS":   "PPLPPAPPPP",
	"NET":  "PAPPLPPAPP",
	"SE":   "PPAPEPPAPP",
	"STAT": "APPEPAPPAP",
}

var attendanceLetter = map[byte]string{'P': "PRESENT", 'L': "LATE", 'A': "ABSENT", 'E': "EXCUSED"}

func (s *state) goldenRows(o *offering, gr *gradeBatch, at *attendanceBatch) {
	g := s.students[0]
	code := o.subject.code
	if !o.sem.current {
		v := goldenPrev[code]
		gr.add(g.id, o.id, "RK1", v.rk1, o.teacher.id)
		gr.add(g.id, o.id, "RK2", v.rk2, o.teacher.id)
		gr.add(g.id, o.id, "EXAM", v.exam, o.teacher.id)
		for _, d := range o.sessions() {
			at.add(g.id, o.id, d, "PRESENT") // previous semester: all present
		}
		return
	}
	gr.add(g.id, o.id, "RK1", goldenCurrRK1[code], o.teacher.id)
	pattern := goldenCurrAttendance[code]
	for i, d := range o.sessions() {
		at.add(g.id, o.id, d, attendanceLetter[pattern[i]])
	}
}
