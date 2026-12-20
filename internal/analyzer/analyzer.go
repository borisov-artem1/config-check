package analyzer

import (
	"os"
	"sort"

	"configcheck/internal/model"
	"configcheck/internal/rules"
)

type Analyzer struct {
	rules     []rules.Rule
	fileRules []rules.FileRule
}

func New(rs []rules.Rule) *Analyzer {
	return &Analyzer{rules: rs, fileRules: rules.AllFileRules()}
}

func NewDefault() *Analyzer {
	return New(rules.All())
}

func (a *Analyzer) Analyze(root any) []model.Problem {
	return sortProblems(a.runContentRules(root))
}

func (a *Analyzer) AnalyzeFile(path string, root any) []model.Problem {
	problems := a.runContentRules(root)

	if info, err := os.Stat(path); err == nil {
		for _, r := range a.fileRules {
			problems = append(problems, r.CheckFile(path, info)...)
		}
	}

	return sortProblems(problems)
}

func (a *Analyzer) runContentRules(root any) []model.Problem {
	var out []model.Problem
	for _, r := range a.rules {
		out = append(out, r.Check(root)...)
	}
	return out
}

func sortProblems(problems []model.Problem) []model.Problem {
	sort.SliceStable(problems, func(i, j int) bool {
		if problems[i].Path == problems[j].Path {
			return problems[i].Rule < problems[j].Rule
		}
		return problems[i].Path < problems[j].Path
	})
	return problems
}
