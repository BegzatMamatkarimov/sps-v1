package service

import (
	"context"
	"slices"

	"sps/internal/auth"
	"sps/internal/domain"
	"sps/internal/httpx"
)

// RatingRowDTO is a row of a rating table.
type RatingRowDTO struct {
	Rank      int     `json:"rank"`
	StudentID string  `json:"studentId"`
	FullName  string  `json:"fullName"`
	GroupName string  `json:"groupName"`
	GPA       float64 `json:"gpa"`
	Points    int     `json:"points"`
	Score     float64 `json:"score"`
	IsMe      bool    `json:"isMe"`
}

// peerSet is the bulk-loaded data of the calling student's peers (their group or their whole course).
type peerSet struct {
	sn        *Snapshots
	entries   []domain.Entry
	groupName map[string]string
	meID      string
}

// loadPeers loads the peers and their snapshots with one query per table. Students without a GPA yet
// are ranked with a GPA of 0.
func (s *Performance) loadPeers(ctx context.Context, a auth.Actor, scope string) (*peerSet, error) {
	if err := requireStudent(a); err != nil {
		return nil, err
	}
	return s.loadPeersOf(ctx, a.UserID, scope)
}

// loadPeersOf is loadPeers for any student the caller may see.
func (s *Performance) loadPeersOf(ctx context.Context, studentID, scope string) (*peerSet, error) {
	groupID, err := s.groupOf(ctx, studentID)
	if err != nil {
		return nil, err
	}
	var peers []peer
	if scope == "course" {
		rows, err := s.q.ListCourseStudents(ctx, groupID)
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			peers = append(peers, peer{r.UserID, r.FullName, r.GroupName})
		}
	} else {
		rows, err := s.q.ListGroupStudents(ctx, groupID)
		if err != nil {
			return nil, err
		}
		for _, r := range rows {
			peers = append(peers, peer{r.UserID, r.FullName, r.GroupName})
		}
	}
	if !slices.ContainsFunc(peers, func(p peer) bool { return p.id == studentID }) {
		return nil, httpx.ErrNotFound // the caller is not among the peers: nothing to rank
	}
	return s.newPeerSet(ctx, peers, studentID)
}

// peer is a ranked student: id, name and the name of their group.
type peer struct{ id, name, group string }

// newPeerSet loads the snapshots of the peers (one query per table) and prepares the ranking entries.
// meID may be empty: staff rankings have no "you" row.
func (s *Performance) newPeerSet(ctx context.Context, peers []peer, meID string) (*peerSet, error) {
	ids := make([]string, len(peers))
	for i, p := range peers {
		ids[i] = p.id
	}
	sn, err := s.LoadSnapshots(ctx, ids)
	if err != nil {
		return nil, err
	}
	ps := &peerSet{sn: sn, entries: make([]domain.Entry, len(peers)), groupName: map[string]string{}, meID: meID}
	for i, p := range peers {
		snap := sn.ByStudent[p.id]
		gpa := 0.0
		if snap.GPA != nil {
			gpa = *snap.GPA
		}
		ps.entries[i] = domain.Entry{StudentID: p.id, Name: p.name, GPA: gpa, Points: snap.Points}
		ps.groupName[p.id] = p.group
	}
	return ps, nil
}

// rank orders the peers in a mode and returns all rows plus the caller's own row.
func (ps *peerSet) rank(mode domain.RatingMode) ([]RatingRowDTO, RatingRowDTO) {
	ranked := domain.Rank(ps.entries, mode, ps.sn.Cfg.Rating)
	rows := make([]RatingRowDTO, len(ranked))
	var mine RatingRowDTO
	for i, r := range ranked {
		rows[i] = RatingRowDTO{
			Rank: r.Rank, StudentID: r.StudentID, FullName: r.Name, GroupName: ps.groupName[r.StudentID],
			GPA: *round2(&r.GPA), Points: r.Points, Score: *round2(&r.Score), IsMe: r.StudentID == ps.meID,
		}
		if rows[i].IsMe {
			mine = rows[i]
		}
	}
	return rows, mine
}

// RatingDTO is the response of GET /student/rating.
type RatingDTO struct {
	Items []RatingRowDTO `json:"items"`
	Me    RatingRowDTO   `json:"me"`
}

// Rating ranks the caller's group or course. mode is "gpa" or "gpa_plus", scope "group" or "course".
func (s *Performance) Rating(ctx context.Context, a auth.Actor, mode domain.RatingMode, scope string) (RatingDTO, error) {
	ps, err := s.loadPeers(ctx, a, scope)
	if err != nil {
		return RatingDTO{}, err
	}
	rows, mine := ps.rank(mode)
	return RatingDTO{Items: rows, Me: mine}, nil
}

// GroupRating ranks one group for staff (the advisor's own group): the same ordering and ties as the
// student rating, without a "you" row (isMe is always false).
func (s *Performance) GroupRating(ctx context.Context, groupID string, mode domain.RatingMode) ([]RatingRowDTO, error) {
	rows, err := s.q.ListGroupStudents(ctx, groupID)
	if err != nil {
		return nil, err
	}
	peers := make([]peer, len(rows))
	for i, r := range rows {
		peers[i] = peer{r.UserID, r.FullName, r.GroupName}
	}
	ps, err := s.newPeerSet(ctx, peers, "")
	if err != nil {
		return nil, err
	}
	out, _ := ps.rank(mode)
	return out, nil
}
