package seed

import "time"

type eventSpec struct {
	typ, title, desc, organizer string
	startOffset, length         int // days from today; duration in days
	deadline                    int // registration deadline, days before start (0 = none)
	tags                        []string
	online                      bool
	city                        string
	url                         string
}

// 6 upcoming (start in the future) and 4 past events, 5 of them hackathons.
var eventSpecs = []eventSpec{
	{"HACKATHON", "Steppe Hack 2027", "48-hour hackathon on digital services for cities and regions. Teams of 3-5, mentors from partner companies.",
		"IT Union of Kazakhstan", 21, 2, 5, []string{"hackathon", "govtech", "teams"}, false, "Astana", "https://steppehack.example.kz"},
	{"HACKATHON", "Altyn Code Student Cup", "Student hackathon: build a working prototype in one weekend. Prizes for the three best teams.",
		"Altyn Code Community", 45, 2, 7, []string{"hackathon", "students", "prototype"}, false, "Almaty", "https://altyncode.example.kz"},
	{"HACKATHON", "Qazaq AI Sprint", "Online sprint on applied machine learning: education, health and logistics tracks.",
		"Qazaq AI Lab", 60, 3, 10, []string{"hackathon", "ai", "online"}, true, "", "https://qazaqai.example.kz/sprint"},
	{"OLYMPIAD", "Open Programming Olympiad of Universities", "Team olympiad in algorithms; the best teams go to the regional final.",
		"Association of IT Universities", 30, 1, 14, []string{"olympiad", "algorithms"}, false, "Karaganda", "https://olympiad.example.kz"},
	{"CONFERENCE", "Digital Kazakhstan: Student Research Conference", "Talks and posters of student research in software engineering and data science.",
		"Faculty of Information Technology", 75, 2, 20, []string{"conference", "research", "publication"}, false, "Astana", ""},
	{"OTHER", "Careers in IT: Open Day", "Meet employers, discuss internships and ask questions about hiring.",
		"Career Center", 12, 1, 0, []string{"career", "internship"}, false, "Astana", ""},
	{"HACKATHON", "Silk Road Data Challenge", "Data hackathon on open transport and trade datasets.",
		"Silk Road Tech Hub", -35, 2, 7, []string{"hackathon", "data"}, false, "Almaty", "https://silkroad.example.kz/data"},
	{"HACKATHON", "Campus Hack Autumn", "University hackathon on tools that make student life easier.",
		"Student Council", -80, 2, 7, []string{"hackathon", "campus", "students"}, false, "Astana", ""},
	{"OLYMPIAD", "Republican Olympiad in Discrete Mathematics", "Individual olympiad for 1st-3rd year students.",
		"Ministry-level olympiad committee", -60, 1, 10, []string{"olympiad", "mathematics"}, false, "Shymkent", ""},
	{"CONFERENCE", "Software Engineering Practice Days", "Industry talks about testing, delivery and code review.",
		"Qazaq Software Guild", -110, 2, 0, []string{"conference", "engineering"}, true, "", "https://practicedays.example.kz"},
}

func (s *state) day(offset int) time.Time { return s.now.AddDate(0, 0, offset) }

func (s *state) events() error {
	for _, e := range eventSpecs {
		start := s.day(e.startOffset)
		end := start.AddDate(0, 0, e.length-1)
		var deadline *time.Time
		if e.deadline > 0 {
			d := start.AddDate(0, 0, -e.deadline)
			deadline = &d
		}
		var url, city *string
		if e.url != "" {
			url = &e.url
		}
		if e.city != "" {
			city = &e.city
		}
		id, err := s.queryID(`insert into events (type, title, description, organizer, start_date, end_date, registration_deadline,
			url, tags, is_online, city, created_by) values ($1::event_type, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) returning id`,
			e.typ, e.title, e.desc, e.organizer, start, end, deadline, url, e.tags, e.online, city, s.dean.id)
		if err != nil {
			return err
		}
		s.eventRows = append(s.eventRows, eventRow{id: id, spec: e, start: start, end: end})
	}
	return nil
}

type eventRow struct {
	id         string
	spec       eventSpec
	start, end time.Time
}

// pastEvents returns the finished events of the given type.
func (s *state) pastEvents(typ string) []eventRow {
	var out []eventRow
	for _, e := range s.eventRows {
		if e.spec.typ == typ && e.end.Before(s.now) {
			out = append(out, e)
		}
	}
	return out
}
