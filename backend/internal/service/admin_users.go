package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/store"
)

// AdminUsers is user management for the dean (docs/api.md#dean).
type AdminUsers struct {
	pool *pgxpool.Pool
	q    *store.Queries
	now  func() time.Time
}

func NewAdminUsers(pool *pgxpool.Pool, q *store.Queries, now func() time.Time) *AdminUsers {
	if now == nil {
		now = time.Now
	}
	return &AdminUsers{pool: pool, q: q, now: now}
}

// AdminUserDTO is one account in the admin list.
type AdminUserDTO struct {
	ID            string    `json:"id"`
	Email         string    `json:"email"`
	FullName      string    `json:"fullName"`
	Role          auth.Role `json:"role"`
	IsActive      bool      `json:"isActive"`
	Group         *Group    `json:"group,omitempty"`
	StudentNumber *string   `json:"studentNumber,omitempty"`
}

// UserCreateInput is the body of POST /dean/users. A student needs groupId and studentNumber, the other roles must not send them.
type UserCreateInput struct {
	Email         string `json:"email" validate:"required,email,max=254"`
	FullName      string `json:"fullName" validate:"required,max=120"`
	Role          string `json:"role" validate:"required,oneof=STUDENT TEACHER ADVISOR DEAN"`
	GroupID       string `json:"groupId" validate:"omitempty,uuid"`
	StudentNumber string `json:"studentNumber" validate:"max=30"`
}

// UserUpdateInput is the body of PATCH /dean/users/{id}; the role is not editable.
type UserUpdateInput struct {
	Email         string `json:"email" validate:"required,email,max=254"`
	FullName      string `json:"fullName" validate:"required,max=120"`
	IsActive      *bool  `json:"isActive" validate:"required"`
	GroupID       string `json:"groupId" validate:"omitempty,uuid"`
	StudentNumber string `json:"studentNumber" validate:"max=30"`
}

// UserFilter is the query of GET /dean/users.
type UserFilter struct {
	Role     string
	Q        string
	IsActive *bool
	Page     int
	Limit    int
}

func adminUserDTO(id, email, name string, role store.UserRole, active bool, groupID, groupName, number *string) AdminUserDTO {
	u := AdminUserDTO{ID: id, Email: email, FullName: name, Role: auth.Role(role), IsActive: active, StudentNumber: number}
	if groupID != nil && groupName != nil {
		u.Group = &Group{ID: *groupID, Name: *groupName}
	}
	return u
}

// likeEscape makes % and _ typed by the dean match literally in the search query.
func likeEscape(q string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)
}

// List returns one page of accounts and the total number matching the filter.
func (s *AdminUsers) List(ctx context.Context, a auth.Actor, f UserFilter) ([]AdminUserDTO, int, error) {
	if err := requireDean(a); err != nil {
		return nil, 0, err
	}
	p := store.AdminListUsersParams{
		IsActive: f.IsActive, Q: strPtr(likeEscape(strings.TrimSpace(f.Q))),
		PageLimit: int32(f.Limit), PageOffset: int32((f.Page - 1) * f.Limit),
	}
	if f.Role != "" {
		r := store.UserRole(f.Role)
		p.Role = &r
	}
	rows, err := s.q.AdminListUsers(ctx, p)
	if err != nil {
		return nil, 0, err
	}
	out := make([]AdminUserDTO, len(rows))
	total := 0
	if len(rows) == 0 && f.Page > 1 { // a page past the end: the window count has no row to ride on
		n, err := s.q.AdminCountUsers(ctx, store.AdminCountUsersParams{Role: p.Role, IsActive: p.IsActive, Q: p.Q})
		if err != nil {
			return nil, 0, err
		}
		total = int(n)
	}
	for i, r := range rows {
		out[i] = adminUserDTO(r.ID, r.Email, r.FullName, r.Role, r.IsActive, r.GroupID, r.GroupName, r.StudentNumber)
		total = int(r.Total)
	}
	return out, total, nil
}

func (s *AdminUsers) get(ctx context.Context, id string) (AdminUserDTO, error) {
	r, err := s.q.AdminGetUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return AdminUserDTO{}, httpx.ErrNotFound
	}
	if err != nil {
		return AdminUserDTO{}, err
	}
	return adminUserDTO(r.ID, r.Email, r.FullName, r.Role, r.IsActive, r.GroupID, r.GroupName, r.StudentNumber), nil
}

// checkStudentFields enforces "a student has a group and a number, nobody else does" and that the group exists.
// It returns the course of the group for a student.
func (s *AdminUsers) checkStudentFields(ctx context.Context, isStudent bool, groupID, number string) (int, error) {
	fields := map[string]string{}
	number = strings.TrimSpace(number)
	if isStudent {
		if groupID == "" {
			fields["groupId"] = "required"
		}
		if number == "" {
			fields["studentNumber"] = "required"
		}
	} else {
		if groupID != "" {
			fields["groupId"] = "invalid"
		}
		if number != "" {
			fields["studentNumber"] = "invalid"
		}
	}
	course := 0
	if isStudent && groupID != "" {
		c, err := s.q.AdminGroupCourse(ctx, groupID)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			fields["groupId"] = "invalid"
		case err != nil:
			return 0, err
		default:
			course = int(c)
		}
	}
	if len(fields) > 0 {
		return 0, httpx.ErrValidation{Fields: fields}
	}
	return course, nil
}

// isUnique reports a unique-constraint violation (duplicate email or student number).
func isUnique(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505"
}

// Create adds an account with a random one-time password, which is returned once and never stored in clear.
func (s *AdminUsers) Create(ctx context.Context, a auth.Actor, in UserCreateInput) (AdminUserDTO, string, error) {
	if err := requireDean(a); err != nil {
		return AdminUserDTO{}, "", err
	}
	if err := blank("fullName", in.FullName, "email", in.Email); err != nil {
		return AdminUserDTO{}, "", err
	}
	isStudent := in.Role == string(auth.RoleStudent)
	course, err := s.checkStudentFields(ctx, isStudent, in.GroupID, in.StudentNumber)
	if err != nil {
		return AdminUserDTO{}, "", err
	}
	password, err := auth.GeneratePassword()
	if err != nil {
		return AdminUserDTO{}, "", err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return AdminUserDTO{}, "", err
	}
	var id string
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		var err error
		id, err = q.AdminInsertUser(ctx, store.AdminInsertUserParams{
			Lower: strings.TrimSpace(in.Email), PasswordHash: hash, FullName: strings.TrimSpace(in.FullName), Role: store.UserRole(in.Role),
		})
		if err != nil || !isStudent {
			return err
		}
		return q.AdminInsertStudentProfile(ctx, store.AdminInsertStudentProfileParams{
			UserID: id, GroupID: in.GroupID, StudentNumber: strings.TrimSpace(in.StudentNumber),
			EnrollmentYear: int32(s.now().Year() - (course - 1)),
		})
	})
	if isUnique(err) {
		return AdminUserDTO{}, "", httpx.ErrConflict
	}
	if err != nil {
		return AdminUserDTO{}, "", err
	}
	u, err := s.get(ctx, id)
	return u, password, err
}

// Update changes the profile of an account. The role is fixed; the dean cannot deactivate their own account.
func (s *AdminUsers) Update(ctx context.Context, a auth.Actor, id string, in UserUpdateInput) (AdminUserDTO, error) {
	if err := requireDean(a); err != nil {
		return AdminUserDTO{}, err
	}
	if err := blank("fullName", in.FullName, "email", in.Email); err != nil {
		return AdminUserDTO{}, err
	}
	if !httpx.IsUUID(id) {
		return AdminUserDTO{}, httpx.ErrNotFound
	}
	cur, err := s.get(ctx, id)
	if err != nil {
		return AdminUserDTO{}, err
	}
	if id == a.UserID && !*in.IsActive {
		return AdminUserDTO{}, httpx.ErrValidation{Fields: map[string]string{"isActive": "invalid"}}
	}
	if _, err := s.checkStudentFields(ctx, cur.Role == auth.RoleStudent, in.GroupID, in.StudentNumber); err != nil {
		return AdminUserDTO{}, err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if _, err := q.AdminUpdateUser(ctx, store.AdminUpdateUserParams{
			ID: id, Lower: strings.TrimSpace(in.Email), FullName: strings.TrimSpace(in.FullName), IsActive: *in.IsActive,
		}); err != nil {
			return err
		}
		if cur.Role != auth.RoleStudent {
			return nil
		}
		n, err := q.AdminUpdateStudentProfile(ctx, store.AdminUpdateStudentProfileParams{
			UserID: id, GroupID: in.GroupID, StudentNumber: strings.TrimSpace(in.StudentNumber),
		})
		if err == nil && n == 0 {
			return errors.New("student has no profile row")
		}
		return err
	})
	if isUnique(err) {
		return AdminUserDTO{}, httpx.ErrConflict
	}
	if err != nil {
		return AdminUserDTO{}, err
	}
	return s.get(ctx, id)
}

// ResetPassword sets a new random password and returns it once.
func (s *AdminUsers) ResetPassword(ctx context.Context, a auth.Actor, id string) (string, error) {
	if err := requireDean(a); err != nil {
		return "", err
	}
	if !httpx.IsUUID(id) {
		return "", httpx.ErrNotFound
	}
	password, err := auth.GeneratePassword()
	if err != nil {
		return "", err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return "", err
	}
	n, err := s.q.UpdateUserPassword(ctx, store.UpdateUserPasswordParams{ID: id, PasswordHash: hash})
	if err != nil {
		return "", err
	}
	if n == 0 {
		return "", httpx.ErrNotFound
	}
	return password, nil
}
