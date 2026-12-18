// Command api runs the SPS API: serve (default), migrate, seed, create-dean, ml-train.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"sps/internal/ai"
	"sps/internal/config"
	"sps/internal/handler"
	"sps/internal/seed"
	"sps/internal/store"
)

func main() {
	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	switch cmd {
	case "serve":
		if err := serve(); err != nil {
			slog.Error("serve failed", "err", err)
			os.Exit(1)
		}
	case "migrate":
		if err := migrate(); err != nil {
			slog.Error("migrate failed", "err", err)
			os.Exit(1)
		}
	case "seed":
		if err := runSeed(os.Args[2:]); err != nil {
			slog.Error("seed failed", "err", err)
			os.Exit(1)
		}
	case "create-dean":
		if err := runCreateDean(os.Args[2:]); err != nil {
			slog.Error("create-dean failed", "err", err)
			os.Exit(1)
		}
	case "ml-train":
		if err := runMLTrain(os.Args[2:]); err != nil {
			slog.Error("ml-train failed", "err", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q (serve|migrate|seed|create-dean|ml-train)\n", cmd)
		os.Exit(2)
	}
}

func migrate() error {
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
	return store.Migrate(ctx, pool)
}

// runSeed replaces ALL data with the demo dataset, so it refuses to run in production unless
// ALLOW_DEMO_SEED=true. `seed --reference` only inserts the missing reference data and is always allowed.
func runSeed(args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	reference, err := seedMode(cfg, args)
	if err != nil {
		return err
	}
	ctx := context.Background()
	pool, err := store.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if reference {
		if err := seed.Reference(ctx, pool); err != nil {
			return err
		}
		slog.Info("reference data complete")
		return nil
	}
	if err := seed.Run(ctx, pool); err != nil {
		return err
	}
	slog.Info("seed complete")
	return nil
}

func serve() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	pool, err := store.NewPool(context.Background(), cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	deps := handler.Deps{DB: pool, JWTSecret: []byte(cfg.JWTSecret), UploadDir: cfg.UploadDir, Production: cfg.AppEnv == "production", Proxies: cfg.TrustedProxies}
	chain := ai.BuildChain(cfg.AI)
	slog.Info("assistant providers", "order", chain.Names())
	deps.Assistant = ai.NewAssistant(chain, ai.DefaultRegistry(deps.AIServices()), nil)
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler.NewRouter(deps),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	errc := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", srv.Addr)
		errc <- srv.ListenAndServe()
	}()
	select {
	case err := <-errc:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		slog.Info("shutting down")
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// seedMode decides what `api seed` may do: the demo seed (truncates every table) needs APP_ENV=development
// or ALLOW_DEMO_SEED=true; `--reference` only adds missing reference data and is always allowed.
func seedMode(cfg config.Config, args []string) (reference bool, err error) {
	reference = len(args) == 1 && args[0] == "--reference"
	if len(args) > 0 && !reference {
		return false, errors.New("usage: api seed [--reference]")
	}
	if !reference && !cfg.DemoSeedAllowed() {
		return false, errors.New("refusing to seed: it truncates every table; it needs APP_ENV=development or ALLOW_DEMO_SEED=true (use `seed --reference` for a production database)")
	}
	return reference, nil
}

// runCreateDean creates the first DEAN account of a production database:
// `api create-dean --email a@b.kz --name "Full Name"`; the password comes from SPS_ADMIN_PASSWORD or
// the first line of stdin, never from the command line.
func runCreateDean(args []string) error {
	fs := flag.NewFlagSet("create-dean", flag.ContinueOnError)
	email := fs.String("email", "", "login e-mail")
	name := fs.String("name", "", "full name")
	if err := fs.Parse(args); err != nil {
		return err
	}
	password := os.Getenv("SPS_ADMIN_PASSWORD")
	if password == "" {
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && line == "" {
			return errors.New("password: set SPS_ADMIN_PASSWORD or pipe it to stdin")
		}
		password = strings.TrimRight(line, "\r\n")
	}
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
	if err := seed.CreateDean(ctx, pool, *email, *name, password); err != nil {
		return err
	}
	slog.Info("dean created", "email", strings.ToLower(strings.TrimSpace(*email)))
	return nil
}
