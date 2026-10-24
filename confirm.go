package main

// The plugin, not the host, decides when a name search found "the" work: the first candidate is marked Confirmed (SearchCandidate.confirmed) and a
// host that applies a single confirmed candidate on its own does so; a host that does not know the field looks at the scores and, with these same two
// numbers, reaches the same decision. Everything else stays a suggestion for the identify dialog, ordered by the honest score.
const (
	// confirmScore is the lowest score of a confirmed candidate: the title matched (identical, or a prefix that still ranks as a match) and the year, the
	// shape and the other features did not take it down.
	confirmScore = stopScore
	// confirmLead is how far the first candidate must be ahead of the second one, so that two works that fit equally well are never decided by order.
	confirmLead = closeScore
)

// confirmedIndex returns the index of the candidate to confirm in scores, which are in descending order and cover every candidate found (before any
// limit cuts the list, so that a cut-off second candidate still counts), or -1. A score a hair below the line because of float arithmetic still counts.
func confirmedIndex(scores []float64) int {
	if len(scores) == 0 || scores[0] < confirmScore-1e-9 {
		return -1
	}
	if len(scores) > 1 && scores[0]-scores[1] < confirmLead-1e-9 {
		return -1
	}
	return 0
}
