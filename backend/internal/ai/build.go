package ai

import (
	"sps/internal/config"
)

// Endpoints of the OpenAI-compatible chat-completions APIs (decisions.md #26).
var endpoints = map[string]string{
	"gemini":     "https://generativelanguage.googleapis.com/v1beta/openai/chat/completions",
	"groq":       "https://api.groq.com/openai/v1/chat/completions",
	"openrouter": "https://openrouter.ai/api/v1/chat/completions",
}

// BuildChain makes the provider chain of the configuration: providers in AI_PROVIDERS order,
// those without key or model skipped, and the mock when nothing else is usable.
func BuildChain(cfg config.AIConfig) *Chain {
	var providers []Provider
	var unconfigured []ModelInfo
	for _, name := range cfg.Order {
		if name == "mock" {
			providers = append(providers, Mock{})
			continue
		}
		pc, ok := cfg.Providers[name]
		if !ok || !pc.Ready() {
			unconfigured = append(unconfigured, ModelInfo{Provider: name, Model: pc.Model})
			continue
		}
		providers = append(providers, NewOpenAICompat(ProviderConfig{Name: name, BaseURL: endpoints[name], APIKey: pc.APIKey, Model: pc.Model}))
	}
	if len(providers) == 0 {
		providers = append(providers, Mock{})
	}
	c := NewChain(DefaultFirstChunkTimeout, providers...)
	c.SetUnconfigured(unconfigured)
	return c
}
