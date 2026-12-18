package service

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"sps/internal/auth"
	"sps/internal/domain"
	"sps/internal/httpx"
	"sps/internal/store"
)

// Achievements implements the student side of docs/api.md#achievements and the shared read/review rules.
type Achievements struct {
	pool *pgxpool.Pool
	q    *store.Queries
	now  func() time.Time
}

func NewAchievements(pool *pgxpool.Pool) *Achievements {
	return &Achievements{pool: pool, q: store.New(pool), now: time.Now}
}

// SetClock replaces the time source (tests).
func (s *Achievements) SetClock(now func() time.Time) { s.now = now }

// ---- input ----

type HackathonInput struct {
	TeamName           string   `json:"teamName" validate:"required,max=100"`
	TeamMembers        []string `json:"teamMembers" validate:"required,min=1,max=20,dive,required,max=100"`
	ProjectName        string   `json:"projectName" validate:"required,max=120"`
	ProjectDescription string   `json:"projectDescription" validate:"max=1000"`
	GithubURL          string   `json:"githubUrl" validate:"omitempty,max=300,startswith=https://github.com/"`
	DemoURL            string   `json:"demoUrl" validate:"omitempty,max=300,startswith=https://"`
}

// AchievementInput is the body of POST and PATCH /achievements (docs/api.md#achievements).
type AchievementInput struct {
	Type        string          `json:"type" validate:"required,oneof=HACKATHON OLYMPIAD CERTIFICATE PUBLICATION SPORT"`
	Title       string          `json:"title" validate:"required,max=120"`
	Date        string          `json:"date" validate:"required,datetime=2006-01-02"`
	Level       string          `json:"level" validate:"required,oneof=PARTICIPANT FINALIST PRIZE WINNER"`
	Description string          `json:"description" validate:"max=1000"`
	FileID      string          `json:"fileId" validate:"omitempty,uuid"`
	EventID     string          `json:"eventId" validate:"omitempty,uuid"`
	Hackathon   *HackathonInput `json:"hackathon"`
}

// ---- output ----

type FileDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type HackathonDTO struct {
	TeamName           string   `json:"teamName"`
	TeamMembers        []string `json:"teamMembers"`
	ProjectName        string   `json:"projectName"`
	ProjectDescription *string  `json:"projectDescription,omitempty"`
	GithubURL          *string  `json:"githubUrl,omitempty"`
	DemoURL            *string  `json:"demoUrl,omitempty"`
}

// AchievementDTO is the API shape of an achievement (docs/api.md#shared-types).
type AchievementDTO struct {
	ID            string        `json:"id"`
	StudentID     string        `json:"studentId"`
	StudentName   string        `json:"studentName,omitempty"`
	Type          string        `json:"type"`
	Title         string        `json:"title"`
	Date          string        `json:"date"`
	Level         string        `json:"level"`
	Description   *string       `json:"description,omitempty"`
	File          *FileDTO      `json:"file,omitempty"`
	EventID       *string       `json:"eventId,omitempty"`
	Status        string        `json:"status"`
	Points        int           `json:"points"`
	ReviewComment *string       `json:"reviewComment,omitempty"`
	ReviewedAt    *string       `json:"reviewedAt,omitempty"`
	ReviewerName  *string       `json:"reviewerName,omitempty"`
	Hackathon     *HackathonDTO `json:"hackathon,omitempty"`
	CreatedAt     string        `json:"createdAt"`
}

// FileURL is where an uploaded file is served.
func FileURL(id string) string { return "/api/v1/uploads/" + id }

// achievementRow is the common shape of the rows of GetAchievement and ListStudentAchievements.
type achievementRow struct {
	ID, StudentID, StudentName, Type, Title, Level, Status string
	Date                                                   pgtype.Date
	Description, FileID, FileName, EventID                 *string
	Points                                                 int32
	ReviewComment, ReviewerName                            *string
	ReviewedAt, CreatedAt                                  pgtype.Timestamptz
	TeamName, ProjectName, ProjectDescription              *string
	TeamMembers                                            []string
	GithubURL, DemoURL                                     *string
}

func (r achievementRow) dto() AchievementDTO {
	d := AchievementDTO{
		ID: r.ID, StudentID: r.StudentID, StudentName: r.StudentName, Type: r.Type, Title: r.Title,
		Date: r.Date.Time.Format("2006-01-02"), Level: r.Level, Description: r.Description, EventID: r.EventID,
		Status: r.Status, Points: int(r.Points), ReviewComment: r.ReviewComment, ReviewerName: r.ReviewerName,
		CreatedAt: r.CreatedAt.Time.UTC().Format(time.RFC3339),
	}
	if r.FileID != nil {
		name := ""
		if r.FileName != nil {
			name = *r.FileName
		}
		d.File = &FileDTO{ID: *r.FileID, Name: name, URL: FileURL(*r.FileID)}
	}
	if r.ReviewedAt.Valid {
		t := r.ReviewedAt.Time.UTC().Format(time.RFC3339)
		d.ReviewedAt = &t
	}
	if r.TeamName != nil {
		d.Hackathon = &HackathonDTO{
			TeamName: *r.TeamName, TeamMembers: r.TeamMembers, ProjectDescription: r.ProjectDescription,
			GithubURL: r.GithubURL, DemoURL: r.DemoURL,
		}
		if r.ProjectName != nil {
			d.Hackathon.ProjectName = *r.ProjectName
		}
		if d.Hackathon.TeamMembers == nil {
			d.Hackathon.TeamMembers = []string{}
		}
	}
	return d
}

func fromGet(r store.GetAchievementRow) achievementRow {
	return achievementRow{
		ID: r.ID, StudentID: r.StudentID, StudentName: r.StudentName, Type: r.Type, Title: r.Title, Level: r.Level,
		Status: r.Status, Date: r.Date, Description: r.Description, FileID: r.FileID, FileName: r.FileName,
		EventID: r.EventID, Points: r.Points, ReviewComment: r.ReviewComment, ReviewerName: r.ReviewerName,
		ReviewedAt: r.ReviewedAt, CreatedAt: r.CreatedAt, TeamName: r.TeamName, ProjectName: r.ProjectName,
		ProjectDescription: r.ProjectDescription, TeamMembers: r.TeamMembers, GithubURL: r.GithubUrl, DemoURL: r.DemoUrl,
	}
}

func fromList(r store.ListStudentAchievementsRow) achievementRow {
	return achievementRow{
		ID: r.ID, StudentID: r.StudentID, StudentName: r.StudentName, Type: r.Type, Title: r.Title, Level: r.Level,
		Status: r.Status, Date: r.Date, Description: r.Description, FileID: r.FileID, FileName: r.FileName,
		EventID: r.EventID, Points: r.Points, ReviewComment: r.ReviewComment, ReviewerName: r.ReviewerName,
		ReviewedAt: r.ReviewedAt, CreatedAt: r.CreatedAt, TeamName: r.TeamName, ProjectName: r.ProjectName,
		ProjectDescription: r.ProjectDescription, TeamMembers: r.TeamMembers, GithubURL: r.GithubUrl, DemoURL: r.DemoUrl,
	}
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// ---- reads ----

// List returns the caller's own achievements, newest first; status and type are optional filters.
func (s *Achievements) List(ctx context.Context, a auth.Actor, status, typ string) ([]AchievementDTO, error) {
	if a.Role != auth.RoleStudent {
		return nil, httpx.ErrForbidden
	}
	rows, err := s.q.ListStudentAchievements(ctx, store.ListStudentAchievementsParams{
		StudentID: a.UserID, Status: strPtr(status), Type: strPtr(typ),
	})
	if err != nil {
		return nil, err
	}
	out := make([]AchievementDTO, len(rows))
	for i, r := range rows {
		out[i] = fromList(r).dto()
	}
	return out, nil
}

// loaded is an achievement together with what the access check needs.
type loaded struct {
	row       achievementRow
	advisorID *string
}

// load finds an achievement the actor may see: a student's own, an advisor's own group, any for the dean.
// Anything else is a 404 (a foreign resource inside an allowed area).
func (s *Achievements) load(ctx context.Context, a auth.Actor, id string) (loaded, error) {
	if !httpx.IsUUID(id) {
		return loaded{}, httpx.ErrNotFound
	}
	r, err := s.q.GetAchievement(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return loaded{}, httpx.ErrNotFound
	}
	if err != nil {
		return loaded{}, err
	}
	switch a.Role {
	case auth.RoleStudent:
		if r.StudentID != a.UserID {
			return loaded{}, httpx.ErrNotFound
		}
	case auth.RoleAdvisor:
		if r.AdvisorID == nil || *r.AdvisorID != a.UserID {
			return loaded{}, httpx.ErrNotFound
		}
	case auth.RoleDean:
	default:
		return loaded{}, httpx.ErrForbidden
	}
	return loaded{row: fromGet(r), advisorID: r.AdvisorID}, nil
}

// Get returns one achievement.
func (s *Achievements) Get(ctx context.Context, a auth.Actor, id string) (AchievementDTO, error) {
	l, err := s.load(ctx, a, id)
	if err != nil {
		return AchievementDTO{}, err
	}
	return l.row.dto(), nil
}

// ---- writes (student) ----

// check applies the rules that need more than struct tags and returns the parsed date.
func (s *Achievements) check(ctx context.Context, a auth.Actor, in AchievementInput) (time.Time, error) {
	fields := map[string]string{}
	date, err := time.Parse("2006-01-02", in.Date)
	if err == nil {
		// "not in the future" by the UTC date, with a day of tolerance for students east of Greenwich
		// (their today can already be tomorrow in UTC)
		limit := s.now().UTC().Truncate(24*time.Hour).AddDate(0, 0, 1)
		if date.After(limit) {
			fields["date"] = "out_of_range"
		}
	}
	switch {
	case in.Type == "HACKATHON" && in.Hackathon == nil:
		fields["hackathon"] = "required"
	case in.Type != "HACKATHON" && in.Hackathon != nil:
		fields["hackathon"] = "invalid"
	}
	if in.FileID != "" {
		owner, err := s.q.GetFileOwner(ctx, in.FileID)
		switch {
		case errors.Is(err, pgx.ErrNoRows) || (err == nil && owner != a.UserID):
			fields["fileId"] = "invalid" // unknown, or somebody else's file
		case err != nil:
			return time.Time{}, err
		}
	}
	if in.EventID != "" {
		ok, err := s.q.EventExists(ctx, in.EventID)
		if err != nil {
			return time.Time{}, err
		}
		if !ok {
			fields["eventId"] = "invalid"
		}
	}
	if len(fields) > 0 {
		return time.Time{}, httpx.ErrValidation{Fields: fields}
	}
	return date, nil
}

func pgDate(t time.Time) pgtype.Date { return pgtype.Date{Time: t, Valid: true} }

func hackathonParams(id string, h HackathonInput) store.UpsertHackathonDetailsParams {
	return store.UpsertHackathonDetailsParams{
		AchievementID: id, TeamName: h.TeamName, TeamMembers: h.TeamMembers, ProjectName: h.ProjectName,
		ProjectDescription: strPtr(h.ProjectDescription), GithubUrl: strPtr(h.GithubURL), DemoUrl: strPtr(h.DemoURL),
	}
}

// Create adds a PENDING achievement of the calling student.
func (s *Achievements) Create(ctx context.Context, a auth.Actor, in AchievementInput) (AchievementDTO, error) {
	if a.Role != auth.RoleStudent {
		return AchievementDTO{}, httpx.ErrForbidden
	}
	date, err := s.check(ctx, a, in)
	if err != nil {
		return AchievementDTO{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return AchievementDTO{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)
	id, err := q.InsertAchievement(ctx, store.InsertAchievementParams{
		StudentID: a.UserID, Type: store.AchievementType(in.Type), Title: in.Title, Date: pgDate(date),
		Level: store.AchievementLevel(in.Level), Description: strPtr(in.Description),
		FileID: strPtr(in.FileID), EventID: strPtr(in.EventID),
	})
	if err != nil {
		return AchievementDTO{}, err
	}
	if in.Hackathon != nil {
		if err := q.UpsertHackathonDetails(ctx, hackathonParams(id, *in.Hackathon)); err != nil {
			return AchievementDTO{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return AchievementDTO{}, err
	}
	return s.Get(ctx, a, id)
}

// editable loads an own achievement and refuses an APPROVED one (409).
func (s *Achievements) editable(ctx context.Context, a auth.Actor, id string) error {
	if a.Role != auth.RoleStudent {
		return httpx.ErrForbidden
	}
	l, err := s.load(ctx, a, id)
	if err != nil {
		return err
	}
	if l.row.Status == "APPROVED" {
		return httpx.ErrConflict
	}
	return nil
}

// Update replaces the input fields of an own PENDING or REJECTED achievement. A REJECTED one goes back
// to PENDING and its review fields are cleared. APPROVED → 409.
func (s *Achievements) Update(ctx context.Context, a auth.Actor, id string, in AchievementInput) (AchievementDTO, error) {
	if err := s.editable(ctx, a, id); err != nil {
		return AchievementDTO{}, err
	}
	date, err := s.check(ctx, a, in)
	if err != nil {
		return AchievementDTO{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return AchievementDTO{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := s.q.WithTx(tx)
	n, err := q.UpdateAchievement(ctx, store.UpdateAchievementParams{
		ID: id, Type: store.AchievementType(in.Type), Title: in.Title, Date: pgDate(date),
		Level: store.AchievementLevel(in.Level), Description: strPtr(in.Description),
		FileID: strPtr(in.FileID), EventID: strPtr(in.EventID),
	})
	if err != nil {
		return AchievementDTO{}, err
	}
	if n == 0 {
		return AchievementDTO{}, s.lostRace(ctx, id)
	}
	if in.Hackathon != nil {
		err = q.UpsertHackathonDetails(ctx, hackathonParams(id, *in.Hackathon))
	} else {
		err = q.DeleteHackathonDetails(ctx, id)
	}
	if err != nil {
		return AchievementDTO{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return AchievementDTO{}, err
	}
	return s.Get(ctx, a, id)
}

// Delete removes an own PENDING or REJECTED achievement; APPROVED → 409.
func (s *Achievements) Delete(ctx context.Context, a auth.Actor, id string) error {
	if err := s.editable(ctx, a, id); err != nil {
		return err
	}
	n, err := s.q.DeleteAchievement(ctx, id)
	if err != nil {
		return err
	}
	if n == 0 {
		return s.lostRace(ctx, id)
	}
	return nil
}

// lostRace explains a guarded write that touched no row: the achievement was approved in the meantime
// (409) or does not exist any more (404).
func (s *Achievements) lostRace(ctx context.Context, id string) error {
	if _, err := s.q.GetAchievement(ctx, id); err == nil {
		return httpx.ErrConflict
	}
	return httpx.ErrNotFound
}

// pointsTable loads the achievement_points table.
func (s *Achievements) pointsTable(ctx context.Context) (domain.PointsTable, error) {
	return loadPointsTable(ctx, s.q)
}

func loadPointsTable(ctx context.Context, q *store.Queries) (domain.PointsTable, error) {
	rows, err := q.ListAchievementPoints(ctx)
	if err != nil {
		return nil, err
	}
	t := domain.NewPointsTable()
	for _, r := range rows {
		t.Set(r.Type, r.Level, int(r.Points))
	}
	return t, nil
}

// ListOf returns the achievements of one student, newest first. The caller (staff pages) has already
// checked that the actor may see this student.
func (s *Achievements) ListOf(ctx context.Context, studentID string) ([]AchievementDTO, error) {
	rows, err := s.q.ListStudentAchievements(ctx, store.ListStudentAchievementsParams{StudentID: studentID})
	if err != nil {
		return nil, err
	}
	out := make([]AchievementDTO, len(rows))
	for i, r := range rows {
		out[i] = fromList(r).dto()
	}
	return out, nil
}
