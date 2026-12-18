package ai

import (
	"context"
	"strings"
)

// Mock is the deterministic provider used in tests and when no key is configured: it calls
// the first tool offered to the role, then answers with a short template around the result.
type Mock struct{}

func (Mock) Name() string  { return "mock" }
func (Mock) Model() string { return "mock" }

const (
	mockMaxResult = 600 // runes of tool output echoed into the answer
	mockChunkSize = 24
)

var mockTemplates = map[string]struct{ withData, plain string }{
	"ru": {"Режим без ИИ-провайдера. Данные из системы: ", "Режим без ИИ-провайдера: ключ провайдера не задан, поэтому я не могу ответить подробно."},
	"kk": {"ЖИ провайдері бапталмаған. Жүйедегі деректер: ", "ЖИ провайдері бапталмаған, сондықтан толық жауап бере алмаймын."},
	"en": {"No AI provider is configured. Data from the system: ", "No AI provider is configured, so I cannot answer in detail."},
}

// Chat streams the scripted reply.
func (Mock) Chat(ctx context.Context, req ChatRequest) (<-chan Chunk, error) {
	out := make(chan Chunk)
	go func() {
		defer close(out)
		emit := func(c Chunk) bool { return send(ctx, out, c) }
		last := Message{}
		if n := len(req.Messages); n > 0 {
			last = req.Messages[n-1]
		}
		if last.Role != RoleTool && len(req.Tools) > 0 {
			if emit(Chunk{Kind: ChunkToolCall, ToolCall: ToolCall{ID: "mock-1", Name: req.Tools[0].Name, Arguments: "{}"}}) {
				emit(Chunk{Kind: ChunkDone})
			}
			return
		}
		tpl, ok := mockTemplates[mockLocale(req.Messages)]
		if !ok {
			tpl = mockTemplates["ru"]
		}
		text := tpl.plain
		if last.Role == RoleTool {
			text = tpl.withData + truncateRunes(last.Content, mockMaxResult)
		}
		runes := []rune(text)
		for len(runes) > 0 {
			n := min(mockChunkSize, len(runes))
			if !emit(Chunk{Kind: ChunkText, Text: string(runes[:n])}) {
				return
			}
			runes = runes[n:]
		}
		emit(Chunk{Kind: ChunkDone})
	}()
	return out, nil
}

// mockLocale reads the `Locale: xx` line of the system prompt.
func mockLocale(msgs []Message) string {
	for _, m := range msgs {
		if m.Role != RoleSystem {
			continue
		}
		for _, line := range strings.Split(m.Content, "\n") {
			if v, ok := strings.CutPrefix(line, "Locale: "); ok {
				return strings.TrimSpace(v)
			}
		}
	}
	return "ru"
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
