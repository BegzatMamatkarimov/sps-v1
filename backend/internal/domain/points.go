package domain

// PointsTable maps (achievement type, level) to the points of an approved achievement
// (the achievement_points table).
type PointsTable map[[2]string]int

// NewPointsTable builds a table from rows of (type, level, points).
func NewPointsTable() PointsTable { return PointsTable{} }

// Set records the points of a type and level.
func (t PointsTable) Set(achievementType, level string, points int) {
	t[[2]string{achievementType, level}] = points
}

// PointsFor returns the points of an approved achievement; ok is false when the table has no such row.
// Pending and rejected achievements always have 0 points: callers apply this only at approval.
func PointsFor(t PointsTable, achievementType, level string) (points int, ok bool) {
	points, ok = t[[2]string{achievementType, level}]
	return points, ok
}
