package domain

import "strings"

type ConjunctionJobFilter struct {
	PassWindowID string
	Status       ConjunctionJobStatus
	Search       string
}

func (f ConjunctionJobFilter) Normalize() ConjunctionJobFilter {
	f.PassWindowID = strings.TrimSpace(f.PassWindowID)
	f.Search = strings.TrimSpace(strings.ToLower(f.Search))
	return f
}

func (f ConjunctionJobFilter) Matches(s ConjunctionJob) bool {
	f = f.Normalize()
	if f.PassWindowID != "" && s.PassWindowID != f.PassWindowID {
		return false
	}
	if f.Status != "" && s.Status != f.Status {
		return false
	}
	if f.Search != "" && !strings.Contains(strings.ToLower(s.TaskCode), f.Search) {
		return false
	}
	return true
}
