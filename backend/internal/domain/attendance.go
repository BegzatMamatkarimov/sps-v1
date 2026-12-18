package domain

// AttendanceCounts are the numbers of sessions per status.
type AttendanceCounts struct {
	Present, Late, Absent, Excused int
}

// Sum is the number of all sessions, excused included.
func (c AttendanceCounts) Sum() int { return c.Present + c.Late + c.Absent + c.Excused }

// Add returns the counts of both operands.
func (c AttendanceCounts) Add(o AttendanceCounts) AttendanceCounts {
	return AttendanceCounts{c.Present + o.Present, c.Late + o.Late, c.Absent + o.Absent, c.Excused + o.Excused}
}

// AttendanceRate = (PRESENT + LATE) / (all − EXCUSED) as a percentage 0..100.
// It is nil when nothing counts (no sessions, or all excused).
func AttendanceRate(c AttendanceCounts) *float64 {
	counted := c.Sum() - c.Excused
	if counted <= 0 {
		return nil
	}
	r := float64(c.Present+c.Late) / float64(counted) * 100
	return &r
}
