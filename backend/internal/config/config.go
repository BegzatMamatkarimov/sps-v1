// Package config parses environment variables into a typed struct.
package config

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"sps/internal/httpx"
)

const minProductionSecret = 32

// Values shipped in .env.example and the Makefile; never acceptable in production.
var placeholderSecrets = map[string]bool{"change-me": true, "dev-secret-not-for-production": true}

type Config struct {
	AppEnv      string
	Port        string
	DatabaseURL string
	JWTSecret   string
	UploadDir   string
	// TrustedProxies is TRUSTED_PROXIES: networks whose X-Forwarded-For is believed (default none).
	TrustedProxies httpx.TrustedProxies
	// AllowDemoSeed is ALLOW_DEMO_SEED=true: the destructive demo seed may run in production.
	AllowDemoSeed bool
	AI            AIConfig
}

// AIConfig is the assistant's provider setup (docs/ai-assistant.md#provider-layer).
type AIConfig struct {
	// Order is AI_PROVIDERS: names in priority order (gemini, groq, openrouter, mock).
	Order []string
	// Providers holds key and model of the named remote providers; a provider needs both to be used.
	Providers map[string]AIProvider
}

// AIProvider is the key and model of one remote provider.
type AIProvider struct {
	APIKey string
	Model  string
}

// Ready reports whether the provider can be called.
func (p AIProvider) Ready() bool { return p.APIKey != "" && p.Model != "" }

// RemoteAIProviders are the providers that need a key (everything but mock).
var RemoteAIProviders = []string{"gemini", "groq", "openrouter"}

// Load reads the environment and fails fast when a required variable is missing.
func Load() (Config, error) {
	return load(os.Getenv)
}

func load(get func(string) string) (Config, error) {
	c := Config{
		AppEnv:        orDefault(get("APP_ENV"), "development"),
		Port:          orDefault(get("PORT"), "8080"),
		DatabaseURL:   get("DATABASE_URL"),
		JWTSecret:     get("JWT_SECRET"),
		UploadDir:     orDefault(get("UPLOAD_DIR"), "./uploads"),
		AllowDemoSeed: strings.EqualFold(strings.TrimSpace(get("ALLOW_DEMO_SEED")), "true"),
		AI:            loadAI(get),
	}
	var errs []error
	proxies, err := httpx.ParseTrustedProxies(get("TRUSTED_PROXIES"))
	if err != nil {
		errs = append(errs, err)
	}
	c.TrustedProxies = proxies
	if c.AppEnv != "development" && c.AppEnv != "production" {
		errs = append(errs, fmt.Errorf("APP_ENV must be development or production, got %q", c.AppEnv))
	}
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	if c.JWTSecret == "" {
		errs = append(errs, errors.New("JWT_SECRET is required"))
	}
	for _, name := range c.AI.Order {
		if name != "mock" && !slices.Contains(RemoteAIProviders, name) {
			errs = append(errs, fmt.Errorf("AI_PROVIDERS: unknown provider %q (gemini, groq, openrouter, mock)", name))
		}
	}
	if c.AppEnv == "production" && c.JWTSecret != "" {
		if len(c.JWTSecret) < minProductionSecret || placeholderSecrets[c.JWTSecret] {
			errs = append(errs, fmt.Errorf("JWT_SECRET must be a random value of at least %d bytes in production", minProductionSecret))
		}
	}
	return c, errors.Join(errs...)
}

func loadAI(get func(string) string) AIConfig {
	ai := AIConfig{Providers: map[string]AIProvider{}}
	for _, name := range strings.Split(orDefault(get("AI_PROVIDERS"), "gemini,groq,openrouter,mock"), ",") {
		if name = strings.ToLower(strings.TrimSpace(name)); name != "" {
			ai.Order = append(ai.Order, name)
		}
	}
	for _, name := range RemoteAIProviders {
		prefix := strings.ToUpper(name)
		ai.Providers[name] = AIProvider{
			APIKey: strings.TrimSpace(get(prefix + "_API_KEY")),
			Model:  strings.TrimSpace(get(prefix + "_MODEL")),
		}
	}
	return ai
}

func orDefault(v, d string) string {
	if v == "" {
		return d
	}
	return v
}

// DemoSeedAllowed reports whether `api seed` (it truncates every table) may run: always in development,
// in production only with ALLOW_DEMO_SEED=true.
func (c Config) DemoSeedAllowed() bool {
	return c.AppEnv == "development" || c.AllowDemoSeed
}
