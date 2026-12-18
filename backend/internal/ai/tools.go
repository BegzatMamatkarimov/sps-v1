package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"

	"sps/internal/auth"
	"sps/internal/httpx"
)

// MaxListItems caps every list a tool returns (docs/ai-assistant.md#tools).
const MaxListItems = 20

// Handler runs a tool for the actor. args is the raw JSON the model produced (possibly empty).
// It returns a value that is encoded as the tool result, or an error: a *ToolError is shown
// to the model as it is, anything else is logged and replaced by a generic failure text.
type Handler func(ctx context.Context, actor auth.Actor, args json.RawMessage) (any, error)

// Tool is one capability offered to the model. Tools see only what the actor may see: handlers
// call the same services as the HTTP API and take no user id from their arguments.
type Tool struct {
	Name        string
	Description string
	Schema      json.RawMessage // JSON schema of the arguments object
	Roles       []auth.Role
	Run         Handler
}

// ToolError is a problem the model can act on (bad arguments, unknown tool).
type ToolError struct{ Msg string }

func (e *ToolError) Error() string { return e.Msg }

// Result is what goes back to the model: JSON text, with IsError set for failures.
type Result struct {
	Content string
	IsError bool
}

// Registry holds the tools in a fixed order (the mock provider calls the first one).
type Registry struct {
	tools []Tool
}

// NewRegistry builds a registry; names must be unique.
func NewRegistry(tools ...Tool) *Registry {
	seen := map[string]bool{}
	for _, t := range tools {
		if seen[t.Name] {
			panic("ai: duplicate tool " + t.Name)
		}
		seen[t.Name] = true
	}
	return &Registry{tools: tools}
}

func (t Tool) allows(role auth.Role) bool { return slices.Contains(t.Roles, role) }

// Specs lists the tools the role may use, in registry order.
func (r *Registry) Specs(role auth.Role) []ToolSpec {
	var out []ToolSpec
	for _, t := range r.tools {
		if t.allows(role) {
			out = append(out, ToolSpec{Name: t.Name, Description: t.Description, Parameters: t.Schema})
		}
	}
	return out
}

// Call runs a tool requested by the model. A tool outside the actor's role is reported as unknown,
// so the model learns nothing about tools it was not offered.
func (r *Registry) Call(ctx context.Context, actor auth.Actor, name, args string) Result {
	for _, t := range r.tools {
		if t.Name != name || !t.allows(actor.Role) {
			continue
		}
		raw := json.RawMessage(bytes.TrimSpace([]byte(args)))
		if len(raw) == 0 || string(raw) == "null" {
			raw = json.RawMessage("{}")
		}
		if !json.Valid(raw) {
			return errResult("arguments are not valid JSON")
		}
		v, err := t.Run(ctx, actor, raw)
		if err != nil {
			var te *ToolError
			if errors.As(err, &te) {
				return errResult(te.Msg)
			}
			if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
				return errResult("the request was cancelled")
			}
			if errors.Is(err, httpx.ErrNotFound) {
				return errResult("no data found")
			}
			slog.Error("ai tool failed", "tool", name, "err", err)
			return errResult("the tool failed, try again later")
		}
		b, err := json.Marshal(v)
		if err != nil {
			slog.Error("ai tool result is not encodable", "tool", name, "err", err)
			return errResult("the tool failed, try again later")
		}
		return Result{Content: string(b)}
	}
	return errResult(fmt.Sprintf("unknown tool %q", name))
}

func errResult(msg string) Result {
	b, _ := json.Marshal(map[string]string{"error": msg})
	return Result{Content: string(b), IsError: true}
}

// decodeArgs fills dst from args; unknown fields are ignored (tools take no ids, so a made-up
// "studentId" has no effect).
func decodeArgs(args json.RawMessage, dst any) error {
	if err := json.Unmarshal(args, dst); err != nil {
		return &ToolError{Msg: "arguments do not match the schema: " + err.Error()}
	}
	return nil
}

// oneOf checks an optional enum argument.
func oneOf(name, v string, allowed ...string) error {
	if v == "" || slices.Contains(allowed, v) {
		return nil
	}
	return &ToolError{Msg: fmt.Sprintf("argument %s must be one of %v", name, allowed)}
}

// capList cuts a list to MaxListItems and reports the real size.
func capList[T any](items []T) ([]T, int) {
	total := len(items)
	if total > MaxListItems {
		items = items[:MaxListItems]
	}
	return items, total
}

// DefaultRegistry is the tool set of the assistant.
func DefaultRegistry(s Services) *Registry {
	return NewRegistry(append(studentTools(s), teacherTools(s)...)...)
}
