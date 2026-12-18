package service_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"sps/internal/auth"
	"sps/internal/httpx"
	"sps/internal/service"
	"sps/internal/testutil"
)

func TestChatAnswersAreScopedToTheOwner(t *testing.T) {
	app := testutil.NewApp(t)
	m := testutil.SeedMinimal(t, app)
	app.Truncate(t, "chat_sessions")
	chat := service.NewChat(app.DB)
	ctx := context.Background()
	owner := auth.Actor{UserID: m.StudentID, Role: auth.RoleStudent}
	other := auth.Actor{UserID: m.TeacherID, Role: auth.RoleTeacher}

	s, err := chat.Create(ctx, owner)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chat.SaveAnswer(ctx, other, s.ID, "planted", "p", "m"); !errors.Is(err, httpx.ErrNotFound) {
		t.Fatalf("a foreign answer must be refused, got %v", err)
	}
	if _, err := chat.SaveAnswer(ctx, auth.Actor{UserID: m.AdvisorID, Role: auth.RoleAdvisor}, s.ID, "x", "p", "m"); !errors.Is(err, httpx.ErrForbidden) {
		t.Fatalf("an advisor must be refused, got %v", err)
	}
	if _, err := chat.SaveAnswer(ctx, owner, s.ID, "mine", "p", "m"); err != nil {
		t.Fatal(err)
	}
}

func TestAcceptReturnsOnlyTheLatestMessagesAndNamesTheChat(t *testing.T) {
	app := testutil.NewApp(t)
	m := testutil.SeedMinimal(t, app)
	app.Truncate(t, "chat_sessions")
	chat := service.NewChat(app.DB)
	ctx := context.Background()
	a := auth.Actor{UserID: m.StudentID, Role: auth.RoleStudent}
	s, _ := chat.Create(ctx, a)
	for i := 0; i < 30; i++ {
		history, err := chat.Accept(ctx, a, s.ID, fmt.Sprintf("question %d", i))
		if err != nil {
			t.Fatal(err)
		}
		if len(history) > service.HistoryLimit {
			t.Fatalf("history has %d messages", len(history))
		}
		if i == 29 && (len(history) != service.HistoryLimit || history[len(history)-1].Content != "question 28") {
			t.Fatalf("history = %d messages, last %q", len(history), history[len(history)-1].Content)
		}
	}
	got, _ := chat.Get(ctx, a, s.ID)
	if got.Title != "question 0" || len(got.Messages) != 30 {
		t.Fatalf("title %q, %d messages", got.Title, len(got.Messages))
	}
	if _, err := chat.Accept(ctx, other(m), s.ID, "x"); !errors.Is(err, httpx.ErrNotFound) {
		t.Fatalf("foreign accept: %v", err)
	}
}

func other(m testutil.Minimal) auth.Actor {
	return auth.Actor{UserID: m.TeacherID, Role: auth.RoleTeacher}
}
