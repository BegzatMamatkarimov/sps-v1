package ai

import (
	"fmt"
	"strings"
	"time"

	"sps/internal/auth"
)

// Locales the assistant answers in.
var locales = map[string]string{"ru": "Russian", "kk": "Kazakh", "en": "English"}

// NormalizeLocale returns a supported locale code (ru when unknown).
func NormalizeLocale(l string) string {
	if _, ok := locales[l]; ok {
		return l
	}
	return "ru"
}

// SystemPrompt builds the system message (docs/ai-assistant.md#system-prompt). The `Locale:` line
// is machine-read by the mock provider.
func SystemPrompt(role auth.Role, locale string, now time.Time) string {
	locale = NormalizeLocale(locale)
	var b strings.Builder
	fmt.Fprintf(&b, "You are the academic assistant of the SPS (Student Performance System) university system.\n")
	fmt.Fprintf(&b, "Locale: %s\n", locale)
	fmt.Fprintf(&b, "Answer in the user's language (%s).\n", locales[locale])
	fmt.Fprintf(&b, "The user's role is %s. Today is %s.\n\n", role, now.UTC().Format("2006-01-02"))
	b.WriteString(`Rules:
- Use only data returned by your tools. If a tool returned nothing, say so. Never invent grades, places, risk reasons or events.
- Give specific, actionable advice: which subject pulls the GPA down and how many points are missing for the next letter, how many absences keep attendance above the threshold, which catalog events fit and their deadlines.
- Explain risk using the reason codes in plain words; be supportive, not alarming.
- Do not promise decisions of the dean's office.
- Tools return only the current user's own data. Never discuss other students by name with a student, and never try to look up someone else.
- Refuse requests outside study, performance, achievements and events in one sentence.
- Keep answers short: up to about 150 words, use lists for steps.
`)
	return b.String()
}
