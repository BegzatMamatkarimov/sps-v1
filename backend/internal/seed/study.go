package seed

import (
	"fmt"
	"math"
	"time"
)

type subjectSpec struct {
	code, name string
	credits    int
	teacher    int // index of the teacher in group IS-23-1; other groups rotate it
}

var subjectSpecs = []subjectSpec{
	{"ALG", "Algorithms and Data Structures", 5, 0},
	{"DB", "Databases", 3, 1},
	{"WEB", "Web Development", 4, 0},
	{"DM", "Discrete Mathematics", 3, 2},
	{"OS", "Operating Systems", 4, 0},
	{"NET", "Computer Networks", 3, 3},
	{"SE", "Software Engineering", 4, 0},
	{"STAT", "Probability and Statistics", 3, 4},
}

// subjectTags link subjects to event tags (docs/data-model.md): an event is recommended when its tags meet the
// tags of the student's strong subjects.
var subjectTags = map[string][]string{
	"ALG":  {"algorithms", "olympiad", "hackathon", "prototype"},
	"DB":   {"data", "engineering"},
	"WEB":  {"hackathon", "govtech", "prototype", "campus"},
	"DM":   {"mathematics", "olympiad"},
	"OS":   {"engineering", "online"},
	"NET":  {"engineering", "govtech"},
	"SE":   {"engineering", "teams", "career", "internship"},
	"STAT": {"data", "ai", "research"},
}

// Subjects taught per group in the previous and current semester (4 offerings each).
// IS-23-1, the group of the golden student, gets exactly the four golden subjects in the previous semester.
var (
	prevSubjects = [][]string{
		{"ALG", "DB", "WEB", "DM"},
		{"ALG", "DB", "WEB", "DM"},
		{"DB", "OS", "NET", "STAT"},
	}
	currSubjects = [][]string{
		{"OS", "NET", "SE", "STAT"},
		{"OS", "NET", "SE", "STAT"},
		{"WEB", "SE", "ALG", "DM"},
	}
	// Offerings of the current semester that already have RK2 (about half of all 12; none in IS-23-1,
	// whose golden student has RK1 only).
	currHasRK2 = [][]bool{
		{false, false, false, false},
		{true, true, false, true},
		{true, false, true, true},
	}
)

// Session weekdays of the four offerings of a group (two sessions a week).
var sessionDays = [][2]time.Weekday{
	{time.Monday, time.Wednesday}, {time.Tuesday, time.Thursday}, {time.Wednesday, time.Friday}, {time.Monday, time.Thursday},
}

type semester struct {
	id         string
	name       string
	start, end time.Time
	current    bool
	weeks      int // number of teaching weeks with sessions
}

// mondayOf returns the Monday of the week of t (UTC date).
func mondayOf(t time.Time) time.Time {
	t = t.Truncate(24 * time.Hour)
	return t.AddDate(0, 0, -((int(t.Weekday()) + 6) % 7))
}

// semesterName is "<year> Autumn" for semesters starting from August, "<year> Spring" otherwise.
func semesterName(start time.Time) string {
	if start.Month() >= time.August {
		return fmt.Sprintf("%d Autumn", start.Year())
	}
	return fmt.Sprintf("%d Spring", start.Year())
}

type offering struct {
	id      string
	subject subjectSpec
	group   *group
	teacher user
	sem     *semester
	hasRK2  bool // current semester only
	sess    []time.Time
}

func (o *offering) sessions() []time.Time {
	if o.sess != nil {
		return o.sess
	}
	// Previous semester: 16 weeks. Current semester: 5 weeks so far (10 sessions), as in the golden data.
	idx := 0
	for i, sp := range subjectSpecs {
		if sp.code == o.subject.code {
			idx = i
		}
	}
	days := sessionDays[idx%len(sessionDays)]
	for w := 0; w < o.sem.weeks; w++ {
		monday := o.sem.start.AddDate(0, 0, 7*w)
		for _, wd := range days {
			o.sess = append(o.sess, monday.AddDate(0, 0, (int(wd)+6)%7)) // Monday = 0
		}
	}
	return o.sess
}

func (s *state) study() error {
	// Semesters follow today's date: the current one started 5 weeks ago (10 sessions so far, as in the
	// golden data); the previous one ended before it with a break of 8 weeks.
	currStart := mondayOf(s.now).AddDate(0, 0, -7*5)
	prevStart := currStart.AddDate(0, 0, -7*24)
	sems := []*semester{
		{name: semesterName(prevStart), start: prevStart, end: prevStart.AddDate(0, 0, 7*16-3), weeks: 16},
		{name: semesterName(currStart), start: currStart, end: currStart.AddDate(0, 0, 7*16-3), current: true, weeks: 5},
	}
	for _, sm := range sems {
		id, err := s.queryID("insert into semesters (name, start_date, end_date, is_current) values ($1, $2, $3, $4) returning id",
			sm.name, sm.start, sm.end, sm.current)
		if err != nil {
			return err
		}
		sm.id = id
	}
	s.prev, s.curr = sems[0], sems[1]

	subjectIDs := map[string]string{}
	subjByCode := map[string]subjectSpec{}
	for _, sp := range subjectSpecs {
		tags := subjectTags[sp.code]
		if tags == nil {
			tags = []string{} // NULL would violate the column's not null
		}
		id, err := s.queryID("insert into subjects (code, name, credits, tags) values ($1, $2, $3, $4) returning id", sp.code, sp.name, sp.credits, tags)
		if err != nil {
			return err
		}
		subjectIDs[sp.code] = id
		subjByCode[sp.code] = sp
	}

	for gi := range s.groups {
		g := &s.groups[gi]
		for _, plan := range []struct {
			sem   *semester
			codes []string
		}{{s.prev, prevSubjects[gi]}, {s.curr, currSubjects[gi]}} {
			for oi, code := range plan.codes {
				sp := subjByCode[code]
				teacher := s.teachers[(sp.teacher+gi)%len(s.teachers)]
				id, err := s.queryID(`insert into offerings (subject_id, group_id, teacher_id, semester_id)
					values ($1, $2, $3, $4) returning id`, subjectIDs[code], g.id, teacher.id, plan.sem.id)
				if err != nil {
					return err
				}
				o := &offering{id: id, subject: sp, group: g, teacher: teacher, sem: plan.sem}
				if plan.sem.current {
					o.hasRK2 = currHasRK2[gi][oi]
				}
				s.offerings = append(s.offerings, o)
			}
		}
	}
	return s.gradesAndAttendance()
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// gradesAndAttendance generates the rows of every student. The ability of a student ("ability" in
// 0..1) drives both scores and attendance; the golden student is hand-written (golden.go).
func (s *state) gradesAndAttendance() error {
	s.assignAbilities()
	var gr gradeBatch
	var at attendanceBatch

	for _, o := range s.offerings {
		for _, st := range o.group.students {
			if st.id == s.students[0].id {
				s.goldenRows(o, &gr, &at)
				continue
			}
			a := s.ability[st.id]
			kinds := []string{"RK1"}
			if !o.sem.current {
				kinds = []string{"RK1", "RK2", "EXAM"}
			} else if o.hasRK2 {
				kinds = []string{"RK1", "RK2"}
			}
			noise := 5.0
			if s.lowTier[st.id] {
				noise = 8.0
			}
			for _, k := range kinds {
				score := math.Round(clamp(a*100+(s.rng.Float64()*2-1)*noise, 0, 100))
				gr.add(st.id, o.id, k, score, o.teacher.id)
			}
			// attendance: probability of being present follows the ability
			pPresent := 0.80 + 0.20*a
			if s.lowTier[st.id] {
				pPresent = 0.45 + 0.35*a
			}
			for _, d := range o.sessions() {
				at.add(st.id, o.id, d, s.attendanceStatus(pPresent))
			}
		}
	}
	if err := gr.flush(s); err != nil {
		return err
	}
	return at.flush(s)
}

// assignAbilities makes exactly 6 of the 59 generated students low-ability (they end up at risk);
// together with the golden student (MEDIUM) that is about 12% of 60.
func (s *state) assignAbilities() {
	s.ability = map[string]float64{}
	s.lowTier = map[string]bool{}
	others := s.students[1:]
	for _, i := range s.rng.Perm(len(others))[:6] {
		s.lowTier[others[i].id] = true
	}
	for _, st := range others {
		if s.lowTier[st.id] {
			s.ability[st.id] = 0.25 + 0.20*s.rng.Float64()
		} else {
			s.ability[st.id] = 0.70 + 0.27*s.rng.Float64()
		}
	}
}

func (s *state) attendanceStatus(pPresent float64) string {
	r := s.rng.Float64()
	if r < pPresent {
		return "PRESENT"
	}
	switch rest := s.rng.Float64(); {
	case rest < 0.30:
		return "LATE"
	case rest < 0.80:
		return "ABSENT"
	default:
		return "EXCUSED"
	}
}

type gradeBatch struct {
	student, offering, kind, by []string
	score                       []float64
}

func (b *gradeBatch) add(student, offering, kind string, score float64, by string) {
	b.student = append(b.student, student)
	b.offering = append(b.offering, offering)
	b.kind = append(b.kind, kind)
	b.score = append(b.score, score)
	b.by = append(b.by, by)
}

func (b *gradeBatch) flush(s *state) error {
	return s.exec(`insert into grades (student_id, offering_id, kind, score, updated_by)
		select t.student, t.offering, t.kind::grade_kind, t.score, t.by
		from unnest($1::uuid[], $2::uuid[], $3::text[], $4::numeric[], $5::uuid[]) as t(student, offering, kind, score, by)`,
		b.student, b.offering, b.kind, b.score, b.by)
}

type attendanceBatch struct {
	student, offering, status []string
	day                       []time.Time
}

func (b *attendanceBatch) add(student, offering string, day time.Time, status string) {
	b.student = append(b.student, student)
	b.offering = append(b.offering, offering)
	b.day = append(b.day, day)
	b.status = append(b.status, status)
}

func (b *attendanceBatch) flush(s *state) error {
	return s.exec(`insert into attendance (student_id, offering_id, date, status)
		select t.student, t.offering, t.day, t.status::attendance_status
		from unnest($1::uuid[], $2::uuid[], $3::date[], $4::text[]) as t(student, offering, day, status)`,
		b.student, b.offering, b.day, b.status)
}
