package config

import (
	"slices"
	"testing"
)

func aiEnv(kv map[string]string) (Config, error) {
	env := map[string]string{"DATABASE_URL": "postgres://x", "JWT_SECRET": "s"}
	for k, v := range kv {
		env[k] = v
	}
	return load(func(k string) string { return env[k] })
}

func TestAIConfigDefaults(t *testing.T) {
	c, err := aiEnv(nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"gemini", "groq", "openrouter", "mock"}; !slices.Equal(c.AI.Order, want) {
		t.Fatalf("order = %v", c.AI.Order)
	}
	for _, name := range RemoteAIProviders {
		if c.AI.Providers[name].Ready() {
			t.Fatalf("%s must not be ready without a key", name)
		}
	}
}

func TestAIConfigFromEnv(t *testing.T) {
	c, err := aiEnv(map[string]string{
		"AI_PROVIDERS":   " Groq , mock ",
		"GROQ_API_KEY":   " k ",
		"GROQ_MODEL":     "m",
		"GEMINI_API_KEY": "only-key",
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"groq", "mock"}; !slices.Equal(c.AI.Order, want) {
		t.Fatalf("order = %v", c.AI.Order)
	}
	if g := c.AI.Providers["groq"]; g.APIKey != "k" || g.Model != "m" || !g.Ready() {
		t.Fatalf("groq = %+v", g)
	}
	if c.AI.Providers["gemini"].Ready() {
		t.Fatal("a provider without a model is not ready")
	}
}

func TestAIConfigUnknownProvider(t *testing.T) {
	if _, err := aiEnv(map[string]string{"AI_PROVIDERS": "groq,gpt"}); err == nil {
		t.Fatal("expected an error for an unknown provider")
	}
}
