package analyzer

import (
	"sort"

	"configcheck/internal/model"
	"configcheck/internal/rules"
)

type Analyzer struct {
	rules []rules.Rule
}

func New(rs []rules.Rule) *Analyzer {
	return &Analyzer{rules: rs}
}

func NewDefault() *Analyzer {
	return New(rules.All())
}

func (a *Analyzer) Analyze(root any) []model.Problem {
	var out []model.Problem
	for _, r := range a.rules {
		out = append(out, r.Check(root)...)
	}

	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Path == out[j].Path {
			return out[i].Rule < out[j].Rule
		}
		return out[i].Path < out[j].Path
	})
	return out
}
