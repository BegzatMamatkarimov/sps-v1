package service

import (
	"context"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"sps/internal/auth"
	"sps/internal/store"
	"sps/internal/xlsx"
)

// studyIndex resolves the keys a grades or attendance row uses: a student by number, a subject by code, a
// semester by name, and from them the offering of the student's group.
type studyIndex struct {
	studentByNumber map[string]store.ImportUsersRow
	subjectByCode   map[string]string
	semesterByName  map[string]string // an ambiguous name maps to ""
	offering        map[string]string // group|subject|semester → offering id
}

func (s *Import) loadStudyIndex(ctx context.Context) (*studyIndex, error) {
	users, err := s.q.ImportUsers(ctx)
	if err != nil {
		return nil, err
	}
	subjects, err := s.q.ImportSubjects(ctx)
	if err != nil {
		return nil, err
	}
	sems, err := s.q.ImportSemesters(ctx)
	if err != nil {
		return nil, err
	}
	offs, err := s.q.ImportOfferings(ctx)
	if err != nil {
		return nil, err
	}
	ix := &studyIndex{
		studentByNumber: map[string]store.ImportUsersRow{},
		subjectByCode:   map[string]string{},
		semesterByName:  map[string]string{},
		offering:        map[string]string{},
	}
	for _, u := range users {
		if u.StudentNumber != nil {
			ix.studentByNumber[*u.StudentNumber] = u
		}
	}
	for _, sub := range subjects {
		ix.subjectByCode[strings.ToLower(sub.Code)] = sub.ID
	}
	for _, sem := range sems {
		key := strings.ToLower(sem.Name)
		if _, dup := ix.semesterByName[key]; dup {
			ix.semesterByName[key] = ""
			continue
		}
		ix.semesterByName[key] = sem.ID
	}
	for _, o := range offs {
		ix.offering[importKey(o.GroupID, o.SubjectID, o.SemesterID)] = o.ID
	}
	return ix, nil
}

// resolved is the common part of a grades or attendance row.
type resolved struct {
	studentID, offeringID string
}

// resolve checks the student, subject and semester cells of a row and finds the offering. It records the
// problems on the plan and reports whether the row can go on.
func (ix *studyIndex) resolve(p *importPlan, row xlsx.Row) (resolved, bool) {
	n := row.N
	number, code, sem := row.Cells["student_number"], row.Cells["subject_code"], row.Cells["semester"]
	ok := true
	need := func(v, col string) bool {
		if v == "" {
			p.fail(n, col, "required")
			ok = false
			return false
		}
		return true
	}
	var student store.ImportUsersRow
	if need(number, "student_number") {
		var found bool
		if student, found = ix.studentByNumber[number]; !found {
			p.fail(n, "student_number", "unknown")
			ok = false
		}
	}
	subjectID, semesterID := "", ""
	if need(code, "subject_code") {
		var found bool
		if subjectID, found = ix.subjectByCode[strings.ToLower(code)]; !found {
			p.fail(n, "subject_code", "unknown")
			ok = false
		}
	}
	if need(sem, "semester") {
		id, found := ix.semesterByName[strings.ToLower(sem)]
		switch {
		case !found:
			p.fail(n, "semester", "unknown")
			ok = false
		case id == "":
			p.fail(n, "semester", "ambiguous")
			ok = false
		default:
			semesterID = id
		}
	}
	if !ok {
		return resolved{}, false
	}
	offering, found := ix.offering[importKey(ptrStr(student.GroupID), subjectID, semesterID)]
	if !found {
		p.fail(n, "subject_code", "no_offering") // the subject is not taught to this student's group in that semester
		return resolved{}, false
	}
	return resolved{studentID: student.ID, offeringID: offering}, true
}

type gradeRow struct {
	resolved
	kind  string
	score float64
}

var gradeKinds = map[string]string{"RK1": "RK1", "RK2": "RK2", "EXAM": "EXAM"}

// planGrades checks a grades file. Existing grades with the same score are unchanged; others are updated.
func (s *Import) planGrades(ctx context.Context, tab xlsx.Table) (*importPlan, error) {
	ix, err := s.loadStudyIndex(ctx)
	if err != nil {
		return nil, err
	}
	p := &importPlan{}
	var rows []gradeRow
	seen := map[string]bool{}
	for _, row := range tab.Rows {
		r, ok := ix.resolve(p, row)
		kind, kindOK := gradeKinds[strings.ToUpper(row.Cells["kind"])]
		if row.Cells["kind"] == "" {
			p.fail(row.N, "kind", "required")
		} else if !kindOK {
			p.fail(row.N, "kind", "invalid")
		}
		score, code := parseScore(row.Cells["score"])
		if code != "" {
			p.fail(row.N, "score", code)
		}
		if !ok || !kindOK || code != "" {
			continue
		}
		key := importKey(r.studentID, r.offeringID, kind)
		if seen[key] {
			p.fail(row.N, "kind", "duplicate")
			continue
		}
		seen[key] = true
		rows = append(rows, gradeRow{resolved: r, kind: kind, score: score})
	}

	ids := uniqueStudents(func(yield func(string)) {
		for _, r := range rows {
			yield(r.studentID)
		}
	})
	existing := map[string]float64{}
	if len(ids) > 0 {
		have, err := s.q.ImportGradesFor(ctx, store.ImportGradesForParams{Column1: ids, Column2: offeringIDs(rows, func(r gradeRow) string { return r.offeringID })})
		if err != nil {
			return nil, err
		}
		for _, g := range have {
			existing[importKey(g.StudentID, g.OfferingID, g.Kind)] = g.Score
		}
	}
	var write []gradeRow
	for _, r := range rows {
		old, found := existing[importKey(r.studentID, r.offeringID, r.kind)]
		switch {
		case !found:
			p.created++
			write = append(write, r)
		case old != r.score:
			p.updated++
			write = append(write, r)
		default:
			p.unchanged++
		}
	}
	p.apply = func(ctx context.Context, q *store.Queries, a auth.Actor) error {
		if len(write) == 0 {
			return nil
		}
		// A fixed order keeps two concurrent imports from locking rows crosswise.
		sort.Slice(write, func(i, j int) bool {
			return importKey(write[i].studentID, write[i].offeringID, write[i].kind) < importKey(write[j].studentID, write[j].offeringID, write[j].kind)
		})
		arg := store.ImportUpsertGradesParams{Column5: a.UserID}
		for _, w := range write {
			arg.Column1 = append(arg.Column1, w.studentID)
			arg.Column2 = append(arg.Column2, w.offeringID)
			arg.Column3 = append(arg.Column3, w.kind)
			arg.Column4 = append(arg.Column4, w.score)
		}
		return q.ImportUpsertGrades(ctx, arg)
	}
	return p, nil
}

type attendanceRow struct {
	resolved
	date   pgtype.Date
	status string
}

var attendanceStatuses = map[string]string{"PRESENT": "PRESENT", "ABSENT": "ABSENT", "LATE": "LATE", "EXCUSED": "EXCUSED"}

// planAttendance checks an attendance file the same way.
func (s *Import) planAttendance(ctx context.Context, tab xlsx.Table) (*importPlan, error) {
	ix, err := s.loadStudyIndex(ctx)
	if err != nil {
		return nil, err
	}
	p := &importPlan{}
	var rows []attendanceRow
	seen := map[string]bool{}
	for _, row := range tab.Rows {
		r, ok := ix.resolve(p, row)
		status, statusOK := attendanceStatuses[strings.ToUpper(row.Cells["status"])]
		if row.Cells["status"] == "" {
			p.fail(row.N, "status", "required")
		} else if !statusOK {
			p.fail(row.N, "status", "invalid")
		}
		when, dateOK := xlsx.ParseDate(row.Cells["date"])
		if row.Cells["date"] == "" {
			p.fail(row.N, "date", "required")
		} else if !dateOK {
			p.fail(row.N, "date", "invalid")
		}
		if !ok || !statusOK || !dateOK {
			continue
		}
		key := importKey(r.studentID, r.offeringID, when.Format("2006-01-02"))
		if seen[key] {
			p.fail(row.N, "date", "duplicate")
			continue
		}
		seen[key] = true
		rows = append(rows, attendanceRow{resolved: r, date: pgtype.Date{Time: when, Valid: true}, status: status})
	}

	ids := uniqueStudents(func(yield func(string)) {
		for _, r := range rows {
			yield(r.studentID)
		}
	})
	existing := map[string]string{}
	if len(ids) > 0 {
		have, err := s.q.ImportAttendanceFor(ctx, store.ImportAttendanceForParams{Column1: ids, Column2: offeringIDs(rows, func(r attendanceRow) string { return r.offeringID })})
		if err != nil {
			return nil, err
		}
		for _, a := range have {
			existing[importKey(a.StudentID, a.OfferingID, a.Date.Time.Format("2006-01-02"))] = a.Status
		}
	}
	var write []attendanceRow
	for _, r := range rows {
		old, found := existing[importKey(r.studentID, r.offeringID, r.date.Time.Format("2006-01-02"))]
		switch {
		case !found:
			p.created++
			write = append(write, r)
		case old != r.status:
			p.updated++
			write = append(write, r)
		default:
			p.unchanged++
		}
	}
	p.apply = func(ctx context.Context, q *store.Queries, _ auth.Actor) error {
		if len(write) == 0 {
			return nil
		}
		sort.Slice(write, func(i, j int) bool {
			return importKey(write[i].studentID, write[i].offeringID, write[i].date.Time.Format("2006-01-02")) <
				importKey(write[j].studentID, write[j].offeringID, write[j].date.Time.Format("2006-01-02"))
		})
		var arg store.ImportUpsertAttendanceParams
		for _, w := range write {
			arg.Column1 = append(arg.Column1, w.studentID)
			arg.Column2 = append(arg.Column2, w.offeringID)
			arg.Column3 = append(arg.Column3, w.date)
			arg.Column4 = append(arg.Column4, w.status)
		}
		return q.ImportUpsertAttendance(ctx, arg)
	}
	return p, nil
}

func uniqueStudents(each func(yield func(string))) []string {
	seen := map[string]bool{}
	var out []string
	each(func(id string) {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	})
	return out
}

// offeringIDs lists the distinct offerings of the rows: the lookup of existing rows reads only those.
func offeringIDs[T any](rows []T, id func(T) string) []string {
	return uniqueStudents(func(yield func(string)) {
		for _, r := range rows {
			yield(id(r))
		}
	})
}
