// Package seed fills the database with deterministic demo data (docs/data-model.md#seed).
package seed

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sps/internal/auth"
)

// DemoPassword is the password of every demo account.
const DemoPassword = "demo1234"

// Run truncates every table and inserts the demo data in one transaction.
// The same call always yields the same rows (fixed random seed, fixed ids order).
func Run(ctx context.Context, pool *pgxpool.Pool) error {
	hash, err := auth.HashPassword(DemoPassword)
	if err != nil {
		return err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	now := time.Now().UTC().Truncate(24 * time.Hour)
	s := &state{ctx: ctx, tx: tx, rng: rand.New(rand.NewSource(42)), passwordHash: hash, now: now}
	steps := []struct {
		name string
		fn   func() error
	}{
		{"truncate", s.truncate},
		{"reference data", s.reference},
		{"people", s.people},
		{"study data", s.study},
		{"events", s.events},
		{"achievements", s.achievements},
	}
	for _, st := range steps {
		if err := st.fn(); err != nil {
			return fmt.Errorf("seed %s: %w", st.name, err)
		}
	}
	return tx.Commit(ctx)
}

// state is shared by the seed steps.
type state struct {
	ctx          context.Context
	tx           pgx.Tx
	rng          *rand.Rand
	passwordHash string
	now          time.Time // today (UTC date); events and achievement dates are relative to it

	facultyID string
	groups    []group
	dean      user
	advisors  []user
	teachers  []user
	students  []user // all students, in group order; students[0] is the golden student

	prev, curr *semester
	offerings  []*offering
	ability    map[string]float64 // student id → ability 0..1 (drives scores and attendance)
	lowTier    map[string]bool    // students generated to end up at risk

	eventRows []eventRow
	points    map[string]int // "TYPE/LEVEL" → points, read from achievement_points
}

type user struct {
	id, email, fullName string
}

type group struct {
	id, name string
	course   int
	advisor  user
	students []user
}

func (s *state) exec(sql string, args ...any) error {
	_, err := s.tx.Exec(s.ctx, sql, args...)
	return err
}

func (s *state) queryID(sql string, args ...any) (string, error) {
	var id string
	err := s.tx.QueryRow(s.ctx, sql, args...).Scan(&id)
	return id, err
}

func (s *state) truncate() error {
	return s.exec(`truncate users, faculties, semesters, subjects, grade_scale, achievement_points, settings,
		events, files restart identity cascade`)
}
