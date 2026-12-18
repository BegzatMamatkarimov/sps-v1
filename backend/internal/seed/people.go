package seed

import (
	"fmt"
	"strings"
)

const studentsPerGroup = 20

type groupSpec struct {
	name   string
	course int
	year   int // enrollment year
}

var groupSpecs = []groupSpec{{"IS-23-1", 2, 2023}, {"IS-23-2", 2, 2023}, {"CS-22-1", 3, 2022}}

// Hand-written staff. The first teacher and the first advisor are the demo accounts.
var (
	deanName     = "Ержан Муратович Бекмухамедов"
	advisorNames = []string{"Гульнара Сериковна Абдрахманова", "Марат Оралович Ксенбаев", "Светлана Викторовна Лаптева"}
	teacherNames = []struct{ name, position string }{
		{"Данияр Нурланович Ахметов", "Senior lecturer"},
		{"Ольга Петровна Смирнова", "Associate professor"},
		{"Асель Кайратовна Жумабаева", "Lecturer"},
		{"Тимур Русланович Омаров", "Associate professor"},
		{"Елена Сергеевна Морозова", "Senior lecturer"},
		{"Бауыржан Асханович Султанов", "Professor"},
	}
	goldenName = "Айгерим Талгатовна Касымова"
)

var (
	firstFemale = []string{"Айгерим", "Алия", "Динара", "Мадина", "Асель", "Аружан", "Томирис", "Жанар", "Назерке", "Салтанат",
		"Анастасия", "Екатерина", "Мария", "Ксения", "Виктория", "Дарья", "Полина", "Ульяна", "Камила", "Альбина"}
	firstMale = []string{"Арман", "Данияр", "Ерлан", "Нурсултан", "Санжар", "Бекзат", "Тимур", "Руслан", "Азамат", "Айдос",
		"Александр", "Дмитрий", "Максим", "Андрей", "Артём", "Никита", "Илья", "Кирилл", "Егор", "Владислав"}
	// surnames as {male, female}
	surnames = [][2]string{
		{"Сейткалиев", "Сейткалиева"}, {"Нурпеисов", "Нурпеисова"}, {"Алимбетов", "Алимбетова"}, {"Касенов", "Касенова"},
		{"Темирханов", "Темирханова"}, {"Жаксыбеков", "Жаксыбекова"}, {"Искаков", "Искакова"}, {"Мусаев", "Мусаева"},
		{"Оспанов", "Оспанова"}, {"Байжанов", "Байжанова"}, {"Иванов", "Иванова"}, {"Петров", "Петрова"},
		{"Соколов", "Соколова"}, {"Кузнецов", "Кузнецова"}, {"Васильев", "Васильева"}, {"Попов", "Попова"},
		{"Новиков", "Новикова"}, {"Волков", "Волкова"}, {"Лебедев", "Лебедева"}, {"Козлов", "Козлова"},
	}
)

func demoEmail(prefix string, n int) string {
	if n == 1 {
		return prefix + "@demo.kz"
	}
	return fmt.Sprintf("%s%d@demo.kz", prefix, n)
}

func (s *state) insertUser(email, fullName, role string) (user, error) {
	id, err := s.queryID(`insert into users (email, password_hash, full_name, role) values ($1, $2, $3, $4::user_role) returning id`,
		strings.ToLower(email), s.passwordHash, fullName, role)
	return user{id: id, email: email, fullName: fullName}, err
}

// studentNames returns n distinct full names, deterministic for the fixed random seed.
func (s *state) studentNames(n int) []string {
	taken := map[string]bool{goldenName: true, deanName: true}
	for _, a := range advisorNames {
		taken[a] = true
	}
	var all []string
	for _, sn := range surnames {
		for _, f := range firstFemale {
			all = append(all, f+" "+sn[1])
		}
		for _, m := range firstMale {
			all = append(all, m+" "+sn[0])
		}
	}
	s.rng.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
	out := make([]string, 0, n)
	for _, name := range all {
		if !taken[name] {
			taken[name] = true
			out = append(out, name)
		}
		if len(out) == n {
			break
		}
	}
	return out
}

func (s *state) people() error {
	var err error
	if s.facultyID, err = s.queryID("insert into faculties (name) values ('Факультет информационных технологий') returning id"); err != nil {
		return err
	}
	if s.dean, err = s.insertUser("dean@demo.kz", deanName, "DEAN"); err != nil {
		return err
	}
	for i, name := range advisorNames {
		u, err := s.insertUser(demoEmail("advisor", i+1), name, "ADVISOR")
		if err != nil {
			return err
		}
		s.advisors = append(s.advisors, u)
	}
	for i, t := range teacherNames {
		u, err := s.insertUser(demoEmail("teacher", i+1), t.name, "TEACHER")
		if err != nil {
			return err
		}
		if err := s.exec("insert into teacher_profiles (user_id, faculty_id, position) values ($1, $2, $3)", u.id, s.facultyID, t.position); err != nil {
			return err
		}
		s.teachers = append(s.teachers, u)
	}

	names := s.studentNames(len(groupSpecs)*studentsPerGroup - 1)
	studentSeq := 0
	for gi, spec := range groupSpecs {
		gid, err := s.queryID("insert into groups (name, faculty_id, course, advisor_id) values ($1, $2, $3, $4) returning id",
			spec.name, s.facultyID, spec.course, s.advisors[gi].id)
		if err != nil {
			return err
		}
		g := group{id: gid, name: spec.name, course: spec.course, advisor: s.advisors[gi]}
		for k := 1; k <= studentsPerGroup; k++ {
			studentSeq++
			var email, name string
			if studentSeq == 1 {
				email, name = "student@demo.kz", goldenName // the golden student, see testing.md#golden
			} else {
				email, name = demoEmail("student", studentSeq), names[studentSeq-2]
			}
			u, err := s.insertUser(email, name, "STUDENT")
			if err != nil {
				return err
			}
			number := fmt.Sprintf("%d-%d%02d", spec.year, gi+1, k)
			if err := s.exec("insert into student_profiles (user_id, group_id, student_number, enrollment_year) values ($1, $2, $3, $4)",
				u.id, gid, number, spec.year); err != nil {
				return err
			}
			g.students = append(g.students, u)
			s.students = append(s.students, u)
		}
		s.groups = append(s.groups, g)
	}
	return nil
}
