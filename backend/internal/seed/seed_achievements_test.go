package seed_test

import "testing"

func TestEvents(t *testing.T) {
	app := seeded(t)
	if got := count(t, app, "select count(*) from events"); got != 10 {
		t.Errorf("events: %d", got)
	}
	if got := count(t, app, "select count(*) from events where start_date > current_date"); got != 6 {
		t.Errorf("upcoming events: %d, want 6", got)
	}
	if got := count(t, app, "select count(*) from events where end_date < current_date"); got != 4 {
		t.Errorf("past events: %d, want 4", got)
	}
	if got := count(t, app, "select count(*) from events where type = 'HACKATHON'"); got != 5 {
		t.Errorf("hackathons: %d, want 5", got)
	}
	if got := count(t, app, "select count(*) from events where organizer = '' or title = '' or cardinality(tags) = 0"); got != 0 {
		t.Errorf("events without organizer, title or tags: %d", got)
	}
}

func TestGoldenAchievements(t *testing.T) {
	app := seeded(t)
	eq(t, "golden student's achievements", rows(t, app, `
		select a.type::text, a.level::text, a.status::text, a.points from achievements a
		join users u on u.id = a.student_id where u.email = 'student@demo.kz'`),
		[]string{"HACKATHON|WINNER|APPROVED|30", "CERTIFICATE|PARTICIPANT|PENDING|0"})
	if got := count(t, app, `select count(*) from achievements a join users u on u.id = a.student_id
		join hackathon_details h on h.achievement_id = a.id where u.email = 'student@demo.kz'`); got != 1 {
		t.Errorf("golden hackathon details: %d", got)
	}
}

func TestAchievementsOverview(t *testing.T) {
	app := seeded(t)
	if got := count(t, app, "select count(*) from achievements"); got != 40 {
		t.Errorf("achievements: %d, want 40", got)
	}
	if got := count(t, app, "select count(*) from achievements where status = 'APPROVED'"); got != 24 {
		t.Errorf("approved: %d, want 24 (60%%)", got)
	}
	// at least 3 pending items in IS-23-1 for the advisor demo
	if got := count(t, app, `select count(*) from achievements a join student_profiles sp on sp.user_id = a.student_id
		join groups g on g.id = sp.group_id where g.name = 'IS-23-1' and a.status = 'PENDING'`); got < 3 {
		t.Errorf("pending in IS-23-1: %d, want at least 3", got)
	}
}

func TestApprovedPointsMatchTable(t *testing.T) {
	app := seeded(t)
	if got := count(t, app, `select count(*) from achievements a
		join achievement_points p on p.type = a.type and p.level = a.level
		where a.status = 'APPROVED' and a.points <> p.points`); got != 0 {
		t.Errorf("approved rows with points different from the table: %d", got)
	}
	if got := count(t, app, "select count(*) from achievements where status <> 'APPROVED' and points <> 0"); got != 0 {
		t.Errorf("non-approved rows with points: %d", got)
	}
}

func TestReviewFields(t *testing.T) {
	app := seeded(t)
	// reviewer is the advisor of the student's group; pending rows are not reviewed yet
	if got := count(t, app, `select count(*) from achievements a
		join student_profiles sp on sp.user_id = a.student_id join groups g on g.id = sp.group_id
		where a.status <> 'PENDING' and (a.reviewed_by is distinct from g.advisor_id or a.reviewed_at is null)`); got != 0 {
		t.Errorf("reviewed rows with a wrong reviewer or no date: %d", got)
	}
	if got := count(t, app, "select count(*) from achievements where status = 'PENDING' and (reviewed_by is not null or reviewed_at is not null)"); got != 0 {
		t.Errorf("pending rows already reviewed: %d", got)
	}
	if got := count(t, app, "select count(*) from achievements where status = 'REJECTED' and coalesce(review_comment, '') = ''"); got != 0 {
		t.Errorf("rejected rows without a comment: %d", got)
	}
}

func TestEveryHackathonHasDetails(t *testing.T) {
	app := seeded(t)
	if got := count(t, app, `select count(*) from achievements a left join hackathon_details h on h.achievement_id = a.id
		where a.type = 'HACKATHON' and h.achievement_id is null`); got != 0 {
		t.Errorf("hackathons without details: %d", got)
	}
	if got := count(t, app, `select count(*) from hackathon_details h join achievements a on a.id = h.achievement_id
		where a.type <> 'HACKATHON'`); got != 0 {
		t.Errorf("details on a non-hackathon: %d", got)
	}
	if got := count(t, app, "select count(*) from hackathon_details where cardinality(team_members) < 2"); got != 0 {
		t.Errorf("teams with fewer than 2 members: %d", got)
	}
}
