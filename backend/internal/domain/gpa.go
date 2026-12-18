package domain

// Completed is a completed offering (all three grade components present) of a student.
type Completed struct {
	Subject  string  // subject name, used in risk reasons
	Semester string  // semester id; items of one semester share it
	Credits  int     // credits of the subject
	Total    int     // total score of the offering
	Points   float64 // grade points from the scale
}

// GPA = Σ(points × credits) / Σ credits over completed offerings, unrounded.
// It is nil when there is nothing completed. Round only at output (2 decimals).
func GPA(items []Completed) *float64 {
	var weighted float64
	var credits int
	for _, it := range items {
		weighted += it.Points * float64(it.Credits)
		credits += it.Credits
	}
	if credits == 0 {
		return nil
	}
	g := weighted / float64(credits)
	return &g
}

// CreditsEarned is the sum of credits of offerings whose total is at least debtBelow.
func CreditsEarned(items []Completed, debtBelow int) int {
	var credits int
	for _, it := range items {
		if it.Total >= debtBelow {
			credits += it.Credits
		}
	}
	return credits
}

// Debts returns the subjects of completed offerings whose total is below debtBelow, in input order.
func Debts(items []Completed, debtBelow int) []string {
	var out []string
	for _, it := range items {
		if it.Total < debtBelow {
			out = append(out, it.Subject)
		}
	}
	return out
}

// SemesterGPA is the GPA of one semester.
type SemesterGPA struct {
	Semester string
	GPA      float64
}

// GPAByTrend groups completed offerings by semester and returns the GPA of each semester in the order
// in which the semesters first appear in items (the caller sorts items oldest first for a trend).
func GPAByTrend(items []Completed) []SemesterGPA {
	var order []string
	groups := map[string][]Completed{}
	for _, it := range items {
		if _, seen := groups[it.Semester]; !seen {
			order = append(order, it.Semester)
		}
		groups[it.Semester] = append(groups[it.Semester], it)
	}
	out := make([]SemesterGPA, 0, len(order))
	for _, sem := range order {
		if g := GPA(groups[sem]); g != nil {
			out = append(out, SemesterGPA{Semester: sem, GPA: *g})
		}
	}
	return out
}
