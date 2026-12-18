package service

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"sps/internal/auth"
	"sps/internal/domain"
	"sps/internal/httpx"
	"sps/internal/store"
)

// Reviews is the advisor's side of docs/api.md#achievements: the inbox and the decision.
type Reviews struct {
	q    *store.Queries
	pool *pgxpool.Pool
	ach  *Achievements

	notify *Notifier
}

// SetNotifier turns on the notice to the student after a review.
func (s *Reviews) SetNotifier(n *Notifier) { s.notify = n }

func NewReviews(pool *pgxpool.Pool) *Reviews {
	return &Reviews{q: store.New(pool), pool: pool, ach: NewAchievements(pool)}
}

// ReviewInput is the body of POST /achievements/{id}/review.
type ReviewInput struct {
	Decision string `json:"decision" validate:"required,oneof=APPROVE REJECT"`
	Level    string `json:"level" validate:"omitempty,oneof=PARTICIPANT FINALIST PRIZE WINNER"`
	Comment  string `json:"comment" validate:"max=1000"`
}

func requireAdvisor(a auth.Actor) error {
	if a.Role != auth.RoleAdvisor {
		return httpx.ErrForbidden
	}
	return nil
}

// List returns the achievements of the advisor's groups with a status (PENDING by default).
func (s *Reviews) List(ctx context.Context, a auth.Actor, status string) ([]AchievementDTO, error) {
	if err := requireAdvisor(a); err != nil {
		return nil, err
	}
	if status == "" {
		status = "PENDING"
	}
	rows, err := s.q.ListGroupAchievements(ctx, store.ListGroupAchievementsParams{AdvisorID: &a.UserID, Status: store.AchievementStatus(status)})
	if err != nil {
		return nil, err
	}
	out := make([]AchievementDTO, len(rows))
	for i, r := range rows {
		out[i] = achievementRow{
			ID: r.ID, StudentID: r.StudentID, StudentName: r.StudentName, Type: r.Type, Title: r.Title, Level: r.Level,
			Status: r.Status, Date: r.Date, Description: r.Description, FileID: r.FileID, FileName: r.FileName,
			EventID: r.EventID, Points: r.Points, ReviewComment: r.ReviewComment, ReviewerName: r.ReviewerName,
			ReviewedAt: r.ReviewedAt, CreatedAt: r.CreatedAt, TeamName: r.TeamName, ProjectName: r.ProjectName,
			ProjectDescription: r.ProjectDescription, TeamMembers: r.TeamMembers, GithubURL: r.GithubUrl, DemoURL: r.DemoUrl,
		}.dto()
	}
	return out, nil
}

// PointsByLevel is the achievement_points table as {type: {level: points}}: the review dialog shows the
// points of the level the advisor picks before the decision is sent.
func (s *Reviews) PointsByLevel(ctx context.Context, a auth.Actor) (map[string]map[string]int, error) {
	if err := requireAdvisor(a); err != nil {
		return nil, err
	}
	table, err := loadPointsTable(ctx, s.q)
	if err != nil {
		return nil, err
	}
	out := map[string]map[string]int{}
	for key, points := range table {
		if out[key[0]] == nil {
			out[key[0]] = map[string]int{}
		}
		out[key[0]][key[1]] = points
	}
	return out, nil
}

// Review approves or rejects a PENDING achievement of the advisor's group.
//   - APPROVE sets the points from the achievement_points table (the advisor may correct the level),
//     the reviewer and the time;
//   - REJECT needs a comment (422 comment=required);
//   - a foreign group's achievement is a 404; one that is not PENDING any more is a 409.
func (s *Reviews) Review(ctx context.Context, a auth.Actor, id string, in ReviewInput) (AchievementDTO, error) {
	if err := requireAdvisor(a); err != nil {
		return AchievementDTO{}, err
	}
	l, err := s.ach.load(ctx, a, id) // 404 for an unknown id or another group
	if err != nil {
		return AchievementDTO{}, err
	}
	if l.row.Status != "PENDING" {
		return AchievementDTO{}, httpx.ErrConflict
	}
	level, points := l.row.Level, 0
	var comment *string
	switch in.Decision {
	case "REJECT":
		if in.Comment == "" {
			return AchievementDTO{}, httpx.ErrValidation{Fields: map[string]string{"comment": "required"}}
		}
		comment = strPtr(in.Comment)
	case "APPROVE":
		if in.Level != "" {
			level = in.Level
		}
		table, err := loadPointsTable(ctx, s.q)
		if err != nil {
			return AchievementDTO{}, err
		}
		p, ok := domain.PointsFor(table, l.row.Type, level)
		if !ok {
			return AchievementDTO{}, httpx.ErrValidation{Fields: map[string]string{"level": "invalid"}}
		}
		points = p
		comment = strPtr(in.Comment)
	}
	status := "APPROVED"
	if in.Decision == "REJECT" {
		status = "REJECTED"
	}
	n, err := s.q.ReviewAchievement(ctx, store.ReviewAchievementParams{
		ID: id, Status: store.AchievementStatus(status), Level: store.AchievementLevel(level), Points: int32(points),
		ReviewedBy: &a.UserID, ReviewComment: comment,
		ExpectedType: store.AchievementType(l.row.Type), ExpectedLevel: store.AchievementLevel(l.row.Level),
	})
	if err != nil {
		return AchievementDTO{}, err
	}
	if n == 0 {
		// Somebody decided, or the student changed type or level, between the read and the update. The single
		// guarded UPDATE is the atomic step (a transaction around read + update would add nothing), and the
		// points were computed for exactly the type and level the guard checks.
		return AchievementDTO{}, httpx.ErrConflict
	}
	s.notify.AchievementReviewed(ctx, l.row.StudentID, id, l.row.Title, status)
	return s.ach.Get(ctx, a, id)
}
