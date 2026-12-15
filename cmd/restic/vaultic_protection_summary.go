package main

// Count presentation states, not recovered files, accessible repositories or
// guaranteed coverage. Every profile belongs to exactly one category.
type vaulticProtectionCounts struct {
	Total, Recorded, Running, Review int
}

func (c *vaulticProtectionCounts) add(state vaulticProtectionState) {
	c.Total++
	switch state {
	case vaulticProtectionRecorded:
		c.Recorded++
	case vaulticProtectionRunning:
		c.Running++
	default:
		c.Review++
	}
}
