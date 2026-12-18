package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"sps/internal/store"
)

// Notifier writes the notices of docs/api.md#notifications. It is best effort: a failure is logged and never
// fails the action that caused it. Every method is safe on a nil Notifier (tests and tools that need none).
type Notifier struct {
	q    *store.Queries
	perf *Performance
}

func NewNotifier(q *store.Queries, perf *Performance) *Notifier { return &Notifier{q: q, perf: perf} }

// noticeTimeout bounds the work of one notifier call, which runs inside the request that caused it.
const noticeTimeout = 10 * time.Second

// detach keeps the notice going when the client of the request has already gone: the action is committed,
// so its notice must not be lost with the request context.
func detach(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), noticeTimeout)
}

func (n *Notifier) log(what string, err error) {
	if err != nil {
		slog.Warn("notice not written", "what", what, "err", err)
	}
}

func (n *Notifier) put(ctx context.Context, userID, kind string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return n.q.NotifInsert(ctx, store.NotifInsertParams{UserID: userID, Column2: store.NotificationKind(kind), Payload: b})
}

// AchievementReviewed tells the student the result of a review (status APPROVED or REJECTED).
func (n *Notifier) AchievementReviewed(ctx context.Context, studentID, achievementID, title, status string) {
	if n == nil {
		return
	}
	ctx, cancel := detach(ctx)
	defer cancel()
	n.log("achievement reviewed", n.put(ctx, studentID, NoticeAchievementReviewed,
		map[string]string{"achievementId": achievementID, "title": title, "status": status}))
}

// EventCreated tells every active student about a new event: one row each.
func (n *Notifier) EventCreated(ctx context.Context, eventID, title string) {
	if n == nil {
		return
	}
	ctx, cancel := detach(ctx)
	defer cancel()
	b, _ := json.Marshal(map[string]string{"eventId": eventID, "title": title})
	n.log("event created", n.q.NotifInsertForStudents(ctx, store.NotifInsertForStudentsParams{Column1: store.NotificationKindEVENTCREATED, Payload: b}))
}

// RiskBaseline remembers the current risk level of the students that have none yet. Call it before a change
// that can move the level, so that the check after the change has something to compare with.
func (n *Notifier) RiskBaseline(ctx context.Context, studentIDs []string) {
	if n == nil || len(studentIDs) == 0 {
		return
	}
	ctx, cancel := detach(ctx)
	defer cancel()
	n.log("risk baseline", n.riskPass(ctx, studentIDs, false))
}

// RiskCheck compares the level of the students with the remembered one and announces every change to the
// student and the advisor of their group. A student without a remembered level is remembered silently.
func (n *Notifier) RiskCheck(ctx context.Context, studentIDs []string) {
	if n == nil || len(studentIDs) == 0 {
		return
	}
	ctx, cancel := detach(ctx)
	defer cancel()
	n.log("risk check", n.riskPass(ctx, studentIDs, true))
}

// RiskBaselineAll and RiskCheckAll do the same for every active student (a settings change moves everybody).
func (n *Notifier) RiskBaselineAll(ctx context.Context) {
	if n == nil {
		return
	}
	ctx, cancel := detach(ctx)
	defer cancel()
	if ids, err := n.q.NotifActiveStudentIDs(ctx); err != nil {
		n.log("risk baseline", err)
	} else {
		n.RiskBaseline(ctx, ids)
	}
}

func (n *Notifier) RiskCheckAll(ctx context.Context) {
	if n == nil {
		return
	}
	ctx, cancel := detach(ctx)
	defer cancel()
	if ids, err := n.q.NotifActiveStudentIDs(ctx); err != nil {
		n.log("risk check", err)
	} else {
		n.RiskCheck(ctx, ids)
	}
}

func (n *Notifier) riskPass(ctx context.Context, ids []string, announce bool) error {
	rows, err := n.q.RiskStateList(ctx, ids)
	if err != nil {
		return err
	}
	known := make(map[string]store.RiskStateListRow, len(rows))
	for _, r := range rows {
		known[r.StudentID] = r
	}
	// A baseline only needs the students that have nothing remembered yet; a check needs everybody.
	want := ids
	if !announce {
		want = want[:0:0]
		for _, id := range ids {
			if _, has := known[id]; !has {
				want = append(want, id)
			}
		}
		if len(want) == 0 {
			return nil
		}
	}
	sn, err := n.perf.LoadSnapshots(ctx, want)
	if err != nil {
		return err
	}
	var missing, levels, methods, changed []string
	for _, id := range want {
		snap := sn.ByStudent[id]
		if snap == nil {
			continue
		}
		level, method := string(snap.Risk.Level), string(snap.Method)
		old, has := known[id]
		switch {
		case !has:
			missing, levels, methods = append(missing, id), append(levels, level), append(methods, method)
		case old.Level != level:
			changed = append(changed, id)
		case old.Method != method: // rules ↔ ML with the same level: remembered, not announced
			if err := n.q.RiskStateUpsert(ctx, store.RiskStateUpsertParams{StudentID: id, Level: level, Method: method}); err != nil {
				return err
			}
		}
	}
	if len(missing) > 0 {
		if err := n.q.RiskStateInsertMissing(ctx, store.RiskStateInsertMissingParams{Column1: missing, Column2: levels, Column3: methods}); err != nil {
			return err
		}
	}
	// Moving the remembered level is the claim: of two concurrent requests that see the same change only the
	// one whose UPDATE touches the row announces it.
	var claimed []string
	for _, id := range changed {
		snap := sn.ByStudent[id]
		moved, err := n.q.RiskStateClaim(ctx, store.RiskStateClaimParams{StudentID: id, Level: string(snap.Risk.Level), Method: string(snap.Method)})
		if err != nil {
			return err
		}
		if moved == 1 {
			claimed = append(claimed, id)
		}
	}
	if len(claimed) == 0 {
		return nil
	}
	people, err := n.q.RiskRecipients(ctx, claimed)
	if err != nil {
		return err
	}
	for _, p := range people {
		snap := sn.ByStudent[p.StudentID]
		payload := map[string]string{
			"studentId": p.StudentID, "studentName": p.FullName,
			"from": known[p.StudentID].Level, "to": string(snap.Risk.Level), "method": string(snap.Method),
		}
		n.log("risk changed", n.put(ctx, p.StudentID, NoticeRiskChanged, payload))
		if p.AdvisorID != nil {
			n.log("risk changed", n.put(ctx, *p.AdvisorID, NoticeRiskChanged, payload))
		}
	}
	return nil
}
