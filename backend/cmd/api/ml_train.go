package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"

	"sps/internal/config"
	"sps/internal/mltrain"
	"sps/internal/store"
)

// runMLTrain trains the risk model on the synthetic cohort and writes the artifact and the thesis note.
// The artifact depends on the code only; --demo additionally checks the model on the connected database and
// adds that table to the note (the note is then not reproducible byte for byte, the artifact still is).
func runMLTrain(args []string) error {
	fs := flag.NewFlagSet("ml-train", flag.ContinueOnError)
	out := fs.String("out", "internal/ml/model.json", "path of the model artifact")
	report := fs.String("report", "../docs/thesis-notes/ml.md", "path of the thesis note")
	demo := fs.Bool("demo", false, "also evaluate on the previous semester of the database")
	if err := fs.Parse(args); err != nil {
		return err
	}
	art, err := mltrain.Build()
	if err != nil {
		return err
	}
	b, err := art.Marshal()
	if err != nil {
		return err
	}
	if err := os.WriteFile(*out, b, 0o644); err != nil {
		return err
	}
	var d *mltrain.Demo
	if *demo {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		ctx := context.Background()
		pool, err := store.NewPool(ctx, cfg.DatabaseURL)
		if err != nil {
			return err
		}
		defer pool.Close()
		res, err := mltrain.EvaluateDemo(ctx, pool, art)
		if err != nil {
			return err
		}
		d = &res
	}
	if err := os.WriteFile(*report, []byte(mltrain.Report(art, d)), 0o644); err != nil {
		return err
	}
	slog.Info("model trained", "auc", fmt.Sprintf("%.3f", art.Test.AUC), "rulesAuc", fmt.Sprintf("%.3f", art.Baseline.AUC), "out", *out)
	return nil
}
