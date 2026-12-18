package service

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"sps/internal/auth"
	"sps/internal/domain"
	"sps/internal/httpx"
	"sps/internal/report"
	"sps/internal/store"
	"sps/internal/xlsx"
)

// Report formats of the download endpoints.
const (
	FormatPDF  = "pdf"
	FormatXLSX = "xlsx"
)

// ReportFile is a finished document ready to be sent.
type ReportFile struct {
	Data        []byte
	ContentType string
	Filename    string
}

// Reports builds the downloadable documents: a transcript and a portfolio of one student, and the report of
// one group. Access follows docs/api.md#access: a student sees their own documents, an advisor those of their
// own group, the dean everybody's; a teacher none. The labels come in the language the user saved.
type Reports struct {
	q     *store.Queries
	perf  *Performance
	staff *Staff
	ach   *Achievements
	now   func() time.Time
}

func NewReports(q *store.Queries, perf *Performance, staff *Staff, ach *Achievements, now func() time.Time) *Reports {
	if now == nil {
		now = time.Now
	}
	return &Reports{q: q, perf: perf, staff: staff, ach: ach, now: now}
}

// target resolves whose document it is and checks the right to see it. A student gets their own id; a
// foreign id is "not found".
func (s *Reports) target(ctx context.Context, a auth.Actor, studentID string) (string, error) {
	switch a.Role {
	case auth.RoleStudent:
		if studentID != "" && studentID != a.UserID {
			return "", httpx.ErrNotFound
		}
		return a.UserID, nil
	case auth.RoleAdvisor, auth.RoleDean:
		if studentID == "" {
			return "", httpx.ErrValidation{Fields: map[string]string{"studentId": "required"}}
		}
		return studentID, s.staff.mayView(ctx, a, studentID)
	}
	return "", httpx.ErrForbidden
}

func (s *Reports) lang(ctx context.Context, a auth.Actor) (report.Lang, error) {
	u, err := s.q.GetUserCard(ctx, a.UserID)
	if err != nil {
		return "", err
	}
	return report.Normalize(u.Locale), nil
}

// score shows a score without trailing zeros (85, 85.5); a missing one is a dash.
func score(v *float64) string {
	if v == nil {
		return "—"
	}
	return strconv.FormatFloat(*v, 'f', -1, 64)
}

func fixed(v *float64, digits int) string {
	if v == nil {
		return "—"
	}
	return strconv.FormatFloat(*v, 'f', digits, 64)
}

func orDash[T any](v *T, f func(T) string) string {
	if v == nil {
		return "—"
	}
	return f(*v)
}

// numCell is a number cell for Excel (so it sorts and sums), a dash when there is no value.
func numCell(v *float64) any {
	if v == nil {
		return "—"
	}
	return *v
}

func intPtrToFloat(v *int) *float64 {
	if v == nil {
		return nil
	}
	f := float64(*v)
	return &f
}

func safeName(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		// letters of any script stay: Content-Disposition carries them as RFC 6266 filename*
		case unicode.IsLetter(r), unicode.IsDigit(r), r == '-', r == '_':
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "report"
	}
	return b.String()
}

// studentHeader writes the name, group and number of a student under the title.
func (s *Reports) studentHeader(d *report.Doc, l report.Lang, name, group, number string) {
	d.Paragraph(fmt.Sprintf("%s: %s", report.T(l, "student"), name))
	d.Paragraph(fmt.Sprintf("%s: %s    %s: %s", report.T(l, "group"), group, report.T(l, "studentNumber"), number))
	d.Paragraph(fmt.Sprintf("%s: %s", report.T(l, "generated"), s.now().UTC().Format("2006-01-02")))
}

// transcriptRows are the grade rows of every semester, oldest first, with the semester GPA of each.
type transcriptSemester struct {
	name string
	gpa  *float64
	rows []GradeRowDTO
}

func (s *Reports) semesters(ctx context.Context, studentID string) ([]transcriptSemester, error) {
	sems, err := s.perf.Semesters(ctx) // newest first
	if err != nil {
		return nil, err
	}
	slices.Reverse(sems)
	var out []transcriptSemester
	for _, sm := range sems {
		g, err := s.perf.GradesOf(ctx, studentID, sm.ID)
		if err != nil {
			return nil, err
		}
		if len(g.Items) == 0 {
			continue
		}
		out = append(out, transcriptSemester{name: sm.Name, gpa: g.SemesterGPA, rows: g.Items})
	}
	return out, nil
}

// Transcript is the grades of every semester with the GPA, as a PDF or an Excel sheet.
func (s *Reports) Transcript(ctx context.Context, a auth.Actor, studentID, format string) (ReportFile, error) {
	id, err := s.target(ctx, a, studentID)
	if err != nil {
		return ReportFile{}, err
	}
	card, err := s.q.GetUserCard(ctx, id)
	if err != nil {
		return ReportFile{}, httpx.ErrNotFound
	}
	l, err := s.lang(ctx, a)
	if err != nil {
		return ReportFile{}, err
	}
	sum, err := s.perf.SummaryOf(ctx, id)
	if err != nil {
		return ReportFile{}, err
	}
	sems, err := s.semesters(ctx, id)
	if err != nil {
		return ReportFile{}, err
	}
	number := ptrStr(card.StudentNumber)
	name := "transcript-" + safeName(number)

	if format == FormatXLSX {
		headers := []string{"semester", "subject", "credits", "rk1", "rk2", "exam", "total", "letter", "gpaPoints"}
		for i, h := range headers {
			headers[i] = report.T(l, h)
		}
		rows := [][]any{}
		for _, sm := range sems {
			for _, g := range sm.rows {
				rows = append(rows, []any{
					sm.name, g.Subject.Name, g.Subject.Credits, numCell(g.RK1), numCell(g.RK2), numCell(g.Exam),
					numCell(intPtrToFloat(g.Total)), orDash(g.Letter, func(s string) string { return s }), numCell(g.Points),
				})
			}
		}
		b, err := xlsx.Write(report.T(l, "title.transcript"), headers, rows)
		return ReportFile{Data: b, ContentType: xlsxContentType, Filename: name + ".xlsx"}, err
	}

	d, err := report.New(false)
	if err != nil {
		return ReportFile{}, err
	}
	d.Title(report.T(l, "title.transcript"))
	s.studentHeader(d, l, card.FullName, ptrStr(card.GroupName), number)
	d.Paragraph(fmt.Sprintf("%s: %s    %s: %d", report.T(l, "cumGpa"), fixed(sum.GPA, 2), report.T(l, "creditsEarned"), sum.CreditsEarned))
	d.Space(4)
	headers := []string{report.T(l, "subject"), report.T(l, "credits"), report.T(l, "rk1"), report.T(l, "rk2"), report.T(l, "exam"), report.T(l, "total"), report.T(l, "letter"), report.T(l, "gpaPoints")}
	weights := []float64{6, 1.4, 1.2, 1.2, 1.4, 1.2, 1.2, 1.6}
	if len(sems) == 0 {
		d.Paragraph(report.T(l, "noData"))
	}
	for _, sm := range sems {
		d.Heading(fmt.Sprintf("%s: %s    %s: %s", report.T(l, "semester"), sm.name, report.T(l, "semesterGpa"), fixed(sm.gpa, 2)))
		rows := make([][]string, len(sm.rows))
		for i, g := range sm.rows {
			rows[i] = []string{
				g.Subject.Name, strconv.Itoa(g.Subject.Credits), score(g.RK1), score(g.RK2), score(g.Exam),
				orDash(g.Total, strconv.Itoa), orDash(g.Letter, func(s string) string { return s }), fixed(g.Points, 2),
			}
		}
		d.Table(headers, weights, rows)
	}
	return s.finish(d, name+".pdf")
}

func (s *Reports) finish(d *report.Doc, filename string) (ReportFile, error) {
	b, err := d.Bytes()
	return ReportFile{Data: b, ContentType: "application/pdf", Filename: filename}, err
}

const xlsxContentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

// Portfolio lists the approved achievements of a student with their points (PDF only).
func (s *Reports) Portfolio(ctx context.Context, a auth.Actor, studentID string) (ReportFile, error) {
	id, err := s.target(ctx, a, studentID)
	if err != nil {
		return ReportFile{}, err
	}
	card, err := s.q.GetUserCard(ctx, id)
	if err != nil {
		return ReportFile{}, httpx.ErrNotFound
	}
	l, err := s.lang(ctx, a)
	if err != nil {
		return ReportFile{}, err
	}
	all, err := s.ach.ListOf(ctx, id)
	if err != nil {
		return ReportFile{}, err
	}
	var rows [][]string
	total := 0
	for _, x := range all {
		if x.Status != "APPROVED" {
			continue
		}
		total += x.Points
		rows = append(rows, []string{x.Date, x.Title, report.T(l, "type."+x.Type), report.T(l, "level."+x.Level), strconv.Itoa(x.Points)})
	}
	d, err := report.New(false)
	if err != nil {
		return ReportFile{}, err
	}
	d.Title(report.T(l, "title.portfolio"))
	s.studentHeader(d, l, card.FullName, ptrStr(card.GroupName), ptrStr(card.StudentNumber))
	d.Heading(report.T(l, "section.achievements"))
	if len(rows) == 0 {
		d.Paragraph(report.T(l, "noData"))
	} else {
		d.Table([]string{report.T(l, "date"), report.T(l, "achievement"), report.T(l, "type"), report.T(l, "level"), report.T(l, "points")}, []float64{1.6, 6, 2, 2, 1.2}, rows)
		d.Paragraph(fmt.Sprintf("%s: %d", report.T(l, "totalPoints"), total))
	}
	return s.finish(d, "portfolio-"+safeName(ptrStr(card.StudentNumber))+".pdf")
}

// Group is the report of one group for a semester (the current one by default): one row per student.
func (s *Reports) Group(ctx context.Context, a auth.Actor, groupID, semesterID, format string) (ReportFile, error) {
	if a.Role != auth.RoleAdvisor && a.Role != auth.RoleDean {
		return ReportFile{}, httpx.ErrForbidden
	}
	if !httpx.IsUUID(groupID) {
		return ReportFile{}, httpx.ErrNotFound
	}
	if a.Role == auth.RoleAdvisor {
		own, err := s.staff.advisorGroup(ctx, a)
		if err != nil && !errors.Is(err, httpx.ErrNotFound) {
			return ReportFile{}, err
		}
		if err != nil || own.ID != groupID {
			return ReportFile{}, httpx.ErrNotFound // a foreign group looks like a missing one
		}
	}
	people, err := s.q.ListStudentsForDean(ctx, store.ListStudentsForDeanParams{GroupID: &groupID})
	if err != nil {
		return ReportFile{}, err
	}
	groupName := ""
	if len(people) > 0 {
		groupName = people[0].GroupName
	} else if groups, err := s.q.ListGroupsOverview(ctx); err == nil {
		for _, g := range groups {
			if g.ID == groupID {
				groupName = g.Name
			}
		}
	}
	if groupName == "" {
		return ReportFile{}, httpx.ErrNotFound
	}
	ids := make([]string, len(people))
	for i, p := range people {
		ids[i] = p.StudentID
	}
	sn, err := s.perf.LoadSnapshots(ctx, ids)
	if err != nil {
		return ReportFile{}, err
	}
	sem := sn.Current
	if semesterID != "" {
		if !httpx.IsUUID(semesterID) {
			return ReportFile{}, httpx.ErrNotFound
		}
		if sem = sn.Semester(semesterID); sem == nil {
			return ReportFile{}, httpx.ErrNotFound
		}
	}
	semName := "—"
	if sem != nil {
		semName = sem.Name
	}
	l, err := s.lang(ctx, a)
	if err != nil {
		return ReportFile{}, err
	}

	headers := []string{report.T(l, "student"), report.T(l, "studentNumber"), report.T(l, "semesterGpa"), report.T(l, "cumGpa"), report.T(l, "attendance"), report.T(l, "risk"), report.T(l, "points")}
	rows := make([][]string, len(people))
	var gpaSum, gpaN, atRisk float64
	for i, p := range people {
		me := sn.ByStudent[p.StudentID]
		row := []string{p.FullName, p.StudentNumber, "—", "—", "—", "—", "0"}
		if me != nil {
			if sem != nil {
				row[2] = fixed(round2(domain.GPA(me.CompletedIn(sem.ID))), 2)
			}
			row[3] = fixed(round2(me.GPA), 2)
			if me.AttendanceRate != nil {
				row[4] = strconv.Itoa(int(*me.AttendanceRate+0.5)) + "%"
			}
			row[5] = report.T(l, "risk."+string(me.Risk.Level))
			row[6] = strconv.Itoa(me.Points)
			if me.GPA != nil {
				gpaSum += *me.GPA
				gpaN++
			}
			if me.Risk.Level != "LOW" {
				atRisk++
			}
		}
		rows[i] = row
	}
	name := "group-" + safeName(groupName)

	if format == FormatXLSX {
		cells := make([][]any, len(rows))
		for i, r := range rows {
			cells[i] = make([]any, len(r))
			for j, v := range r {
				cells[i][j] = v
				if j == 2 || j == 3 || j == 6 { // GPAs and points are numbers in Excel, not text
					if f, err := strconv.ParseFloat(v, 64); err == nil {
						cells[i][j] = f
					}
				}
			}
		}
		b, err := xlsx.Write(groupName, headers, cells)
		return ReportFile{Data: b, ContentType: xlsxContentType, Filename: name + ".xlsx"}, err
	}

	d, err := report.New(true)
	if err != nil {
		return ReportFile{}, err
	}
	d.Title(report.T(l, "title.group") + ": " + groupName)
	d.Paragraph(fmt.Sprintf("%s: %s    %s: %s", report.T(l, "semester"), semName, report.T(l, "generated"), s.now().UTC().Format("2006-01-02")))
	avg := "—"
	if gpaN > 0 {
		avg = strconv.FormatFloat(gpaSum/gpaN, 'f', 2, 64)
	}
	d.Paragraph(fmt.Sprintf("%s: %d    %s: %s    %s: %d", report.T(l, "students"), len(people), report.T(l, "avgGpa"), avg, report.T(l, "atRisk"), int(atRisk)))
	d.Heading(report.T(l, "section.students"))
	if len(rows) == 0 {
		d.Paragraph(report.T(l, "noData"))
	} else {
		d.Table(headers, []float64{5, 2, 1.8, 2, 1.8, 1.6, 1.2}, rows)
	}
	return s.finish(d, name+".pdf")
}
