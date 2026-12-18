// Package ai holds the assistant: provider layer, tools and the reply loop.
package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
)

// Role of a message in a provider conversation.
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// ToolCall is a model request to run a tool; Arguments is the raw JSON object the model produced.
type ToolCall struct {
	ID        string
	Name      string
	Arguments string
}

// Message is one entry of the conversation sent to a provider.
type Message struct {
	Role       Role
	Content    string
	ToolCalls  []ToolCall // assistant messages that request tools
	ToolCallID string     // tool messages: the call this result answers
}

// ToolSpec describes a tool to the model; Parameters is a JSON schema object.
type ToolSpec struct {
	Name        string
	Description string
	Parameters  json.RawMessage
}

// ChatRequest is one provider call. Without Tools the model must answer in text.
type ChatRequest struct {
	Messages []Message
	Tools    []ToolSpec
}

// ChunkKind tells what a Chunk carries.
type ChunkKind int

const (
	ChunkText     ChunkKind = iota + 1 // Text delta
	ChunkToolCall                      // a complete tool call (arguments fully assembled)
	ChunkDone                          // the stream ended normally; always the last chunk
	ChunkError                         // the stream broke; always the last chunk
)

// Chunk is one streamed piece of a reply.
type Chunk struct {
	Kind     ChunkKind
	Text     string
	ToolCall ToolCall
	Err      error
}

// Provider streams a chat completion. Chat returns an error when the provider cannot start
// the stream at all (HTTP failure); failures after that arrive as a ChunkError.
// The channel is always closed, and the last chunk is ChunkDone or ChunkError.
type Provider interface {
	Name() string
	Model() string
	Chat(ctx context.Context, req ChatRequest) (<-chan Chunk, error)
}

// Errors a provider can report; the chain decides from them whether to try the next provider.
var (
	// ErrRateLimited: the provider answered 429.
	ErrRateLimited = errors.New("ai: provider rate limited")
	// ErrProviderDown: 5xx, network failure, timeout or a malformed stream.
	ErrProviderDown = errors.New("ai: provider unavailable")
	// ErrUnavailable: every provider of the chain failed.
	ErrUnavailable = errors.New("ai: unavailable")
)

// StatusError is a non-200 answer of a provider.
type StatusError struct {
	Provider string
	Status   int
}

func (e *StatusError) Error() string { return fmt.Sprintf("ai: %s answered %d", e.Provider, e.Status) }

// Is maps the status to the sentinel errors.
func (e *StatusError) Is(target error) bool {
	switch target {
	case ErrRateLimited:
		return e.Status == 429
	case ErrProviderDown:
		return e.Status >= 500 || e.Status == 408
	}
	return false
}
