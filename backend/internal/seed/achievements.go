package seed

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

var titlePool = map[string][]string{
	"HACKATHON":   {"Hackathon participation", "Hackathon: web service prototype", "Hackathon: mobile app prototype", "Team hackathon project"},
	"OLYMPIAD":    {"University programming olympiad", "Olympiad in algorithms", "Olympiad in mathematics", "Olympiad in databases"},
	"CERTIFICATE": {"Certificate: Python for Data Analysis", "Certificate: PostgreSQL Fundamentals", "Certificate: English B2 (IELTS preparation)", "Certificate: Cloud Basics", "Certificate: Git and Team Workflow", "Certificate: UX Design Basics"},
	"PUBLICATION": {"Article in the university conference proceedings", "Paper on recommender systems for students", "Article about open data in education", "Poster paper at a student research conference"},
	"SPORT":       {"University chess tournament", "Football league of the faculty", "Inter-university table tennis cup", "Regional athletics competition", "Volleyball university championship"},
}

var (
	teamNames    = []string{"Byte Steppe", "Null Pointers", "Rubber Ducks", "Kok Tobe Devs", "Merge Conflict", "Async Eagles", "Nomad Labs", "Cache Me If You Can"}
	projectNames = []string{"SmartCampus Navigator", "StudyBuddy", "EcoRoute", "QueueLess", "LectureNotes AI", "SafeWalk", "BookSwap", "Timetable Sync"}
	projectDescs = []string{
		"A web service that helps students plan their day between lectures.",
		"A mobile app prototype with offline mode and a simple admin panel.",
		"A tool that visualises open city data for everyday decisions.",
		"A chat-based assistant for questions about university services.",
	}
	approvedComments = []string{"", "", "Подтверждено, документ проверен.", "Отлично, засчитано."}
	rejectedComments = []string{
		"Нет подтверждающего документа, загрузите диплом или сертификат и отправьте заново.",
		"Дата в документе не совпадает с указанной.",
		"Мероприятие не относится к учебным или научным достижениям.",
	}
)

func (s *state) pick(list []string) string { return list[s.rng.Intn(len(list))] }

func (s *state) loadPoints() error {
	rows, err := s.tx.Query(s.ctx, "select type::text, level::text, points from achievement_points")
	if err != nil {
		return err
	}
	defer rows.Close()
	s.points = map[string]int{}
	for rows.Next() {
		var t, l string
		var p int
		if err := rows.Scan(&t, &l, &p); err != nil {
			return err
		}
		s.points[t+"/"+l] = p
	}
	return rows.Err()
}

type achievementSpec struct {
	student user
	group   *group
	typ     string
	level   string
	status  string
	title   string
	date    time.Time
	event   *eventRow
	// golden overrides
	desc string
}

func (s *state) randomLevel() string {
	switch r := s.rng.Float64(); {
	case r < 0.35:
		return "PARTICIPANT"
	case r < 0.60:
		return "FINALIST"
	case r < 0.85:
		return "PRIZE"
	default:
		return "WINNER"
	}
}

func (s *state) groupOf(u user) *group {
	for i := range s.groups {
		for _, st := range s.groups[i].students {
			if st.id == u.id {
				return &s.groups[i]
			}
		}
	}
	return nil
}

func (s *state) achievements() error {
	if err := s.loadPoints(); err != nil {
		return err
	}
	golden := s.students[0]
	gg := s.groupOf(golden)
	hack := s.pastEvents("HACKATHON")
	olymp := s.pastEvents("OLYMPIAD")

	// The golden student's two achievements are hand-written (testing.md#golden).
	specs := []achievementSpec{
		{student: golden, group: gg, typ: "HACKATHON", level: "WINNER", status: "APPROVED", title: hack[0].spec.title,
			date: hack[0].end, event: &hack[0], desc: "First place with the SmartCampus Navigator project."},
		{student: golden, group: gg, typ: "CERTIFICATE", level: "PARTICIPANT", status: "PENDING", title: "Certificate: PostgreSQL Fundamentals",
			date: s.day(-12), desc: "Online course completed, certificate attached."},
	}

	// 38 more: 11 hackathons, 6 olympiads, 9 certificates, 5 publications, 7 sport (40 in total).
	var types []string
	for typ, n := range map[string]int{"HACKATHON": 11, "OLYMPIAD": 6, "CERTIFICATE": 9, "PUBLICATION": 5, "SPORT": 7} {
		for i := 0; i < n; i++ {
			types = append(types, typ)
		}
	}
	sort.Strings(types) // map iteration order is random: fix it before shuffling with the seeded rng
	s.rng.Shuffle(len(types), func(i, j int) { types[i], types[j] = types[j], types[i] })

	// 23 APPROVED + 9 PENDING + 6 REJECTED here; with the golden pair: 24 / 10 / 6 (60% approved).
	var statuses []string
	for _, n := range []struct {
		name  string
		count int
	}{{"APPROVED", 23}, {"PENDING", 9}, {"REJECTED", 6}} {
		for i := 0; i < n.count; i++ {
			statuses = append(statuses, n.name)
		}
	}
	s.rng.Shuffle(len(statuses), func(i, j int) { statuses[i], statuses[j] = statuses[j], statuses[i] })

	others := s.students[1:]
	isStudents := s.groups[0].students[1:] // IS-23-1 without the golden student
	pendingInIS := 0
	for i, typ := range types {
		status := statuses[i]
		var st user
		if status == "PENDING" && pendingInIS < 3 {
			st = isStudents[s.rng.Intn(len(isStudents))] // the advisor demo needs pending items in IS-23-1
			pendingInIS++
		} else {
			st = others[s.rng.Intn(len(others))]
		}
		sp := achievementSpec{student: st, group: s.groupOf(st), typ: typ, status: status, level: s.randomLevel()}
		sp.title = s.pick(titlePool[typ])
		sp.date = s.day(-(5 + s.rng.Intn(280)))
		switch {
		case typ == "HACKATHON" && s.rng.Float64() < 0.6:
			e := hack[s.rng.Intn(len(hack))]
			sp.event, sp.title, sp.date = &e, e.spec.title, e.end
		case typ == "OLYMPIAD" && s.rng.Float64() < 0.6:
			e := olymp[s.rng.Intn(len(olymp))]
			sp.event, sp.title, sp.date = &e, e.spec.title, e.end
		}
		specs = append(specs, sp)
	}
	for _, sp := range specs {
		if err := s.insertAchievement(sp); err != nil {
			return err
		}
	}
	return nil
}

func (s *state) insertAchievement(sp achievementSpec) error {
	points := 0
	var reviewer *string
	var reviewedAt *time.Time
	var comment *string
	switch sp.status {
	case "APPROVED", "REJECTED":
		rid := sp.group.advisor.id
		reviewer = &rid
		at := sp.date.AddDate(0, 0, 3+s.rng.Intn(5))
		if at.After(s.now) {
			at = s.now
		}
		reviewedAt = &at
		var c string
		if sp.status == "APPROVED" {
			points = s.points[sp.typ+"/"+sp.level]
			c = s.pick(approvedComments)
		} else {
			c = s.pick(rejectedComments)
		}
		if c != "" {
			comment = &c
		}
	}
	var desc *string
	if sp.desc != "" {
		desc = &sp.desc
	}
	var eventID *string
	if sp.event != nil {
		eventID = &sp.event.id
	}
	id, err := s.queryID(`insert into achievements (student_id, type, title, date, level, description, event_id, status, points,
		reviewed_by, reviewed_at, review_comment) values ($1, $2::achievement_type, $3, $4, $5::achievement_level, $6, $7,
		$8::achievement_status, $9, $10, $11, $12) returning id`,
		sp.student.id, sp.typ, sp.title, sp.date, sp.level, desc, eventID, sp.status, points, reviewer, reviewedAt, comment)
	if err != nil {
		return err
	}
	if sp.typ != "HACKATHON" {
		return nil
	}
	return s.insertHackathon(id, sp)
}

func slug(s string) string {
	return strings.ReplaceAll(strings.ToLower(s), " ", "-")
}

func (s *state) insertHackathon(achievementID string, sp achievementSpec) error {
	team, project := s.pick(teamNames), s.pick(projectNames)
	desc := s.pick(projectDescs)
	if sp.student.id == s.students[0].id { // golden
		team, project, desc = "Byte Steppe", "SmartCampus Navigator", "A web service that helps students find rooms and plan their day between lectures."
	}
	members := []string{sp.student.fullName}
	teamSize := 3 + s.rng.Intn(2) // drawn once: 3 or 4 members
	for len(members) < teamSize {
		m := s.students[s.rng.Intn(len(s.students))].fullName
		if !contains(members, m) {
			members = append(members, m)
		}
	}
	github := fmt.Sprintf("https://github.com/%s/%s", slug(team), slug(project))
	var demo *string
	if s.rng.Float64() < 0.5 || sp.student.id == s.students[0].id {
		d := fmt.Sprintf("https://%s.example.com", slug(project))
		demo = &d
	}
	return s.exec(`insert into hackathon_details (achievement_id, team_name, team_members, project_name, project_description, github_url, demo_url)
		values ($1, $2, $3, $4, $5, $6, $7)`, achievementID, team, members, project, desc, github, demo)
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
