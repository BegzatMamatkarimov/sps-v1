package mltrain

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"sps/internal/ml"
	"sps/internal/service"
	"sps/internal/store"
)

// Demo is the check of the trained model on real rows of the database: the previous semester of the demo
// seed, cut at its midpoint, against what the students actually ended up with.
type Demo struct {
	Semester  string
	Cutoff    time.Time
	N         int
	Positives int
	ML, Rules ml.Metrics
	Note      string // why there are no metrics, when there are none
}

// EvaluateDemo scores the artifact on the newest finished semester of the connected database. A database
// without a finished semester, or with one class of outcome only, gives a Demo with a Note and no error.
func EvaluateDemo(ctx context.Context, pool *pgxpool.Pool, art ml.Artifact) (Demo, error) {
	perf := service.NewPerformance(store.New(pool))
	sems, err := perf.LoadSemesters(ctx)
	if err != nil {
		return Demo{}, err
	}
	var sem *service.Semester
	for i := range sems { // newest first
		if !sems[i].IsCurrent {
			sem = &sems[i]
			break
		}
	}
	if sem == nil {
		return Demo{Note: "в базе нет завершённого семестра"}, nil
	}
	rows, err := pool.Query(ctx, `select user_id from student_profiles order by user_id`)
	if err != nil {
		return Demo{}, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return Demo{}, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return Demo{}, err
	}
	sn, err := perf.LoadSnapshots(ctx, ids)
	if err != nil {
		return Demo{}, err
	}
	inputs, err := perf.MLInputs(ctx, sn, ids, *sem)
	if err != nil {
		return Demo{}, err
	}
	cutoff := sem.StartDate.Add(sem.EndDate.Sub(sem.StartDate) / 2)
	d := Demo{Semester: sem.Name, Cutoff: cutoff}
	var x [][]float64
	var y []int
	for _, id := range ids {
		in, ok := inputs[id]
		if !ok || in.Outcome == nil {
			continue
		}
		x = append(x, ml.Extract(in.Snapshot, cutoff, art.Data.Cohort.PointsCap))
		y = append(y, *in.Outcome)
		d.Positives += *in.Outcome
	}
	d.N = len(y)
	if d.N == 0 || d.Positives == 0 || d.Positives == d.N {
		d.Note = fmt.Sprintf("в выборке (n = %d) только один класс исхода, метрики не определены", d.N)
		return d, nil
	}
	if d.ML, err = ml.Evaluate(art.Model.PredictAll(x), y, art.Threshold, bootSeed); err != nil {
		return Demo{}, errors.Join(errors.New("demo: ml"), err)
	}
	if d.Rules, err = ml.Evaluate(RulesScores(x, sn.Cfg.Risk), y, RulesThreshold, bootSeed); err != nil {
		return Demo{}, errors.Join(errors.New("demo: rules"), err)
	}
	return d, nil
}
