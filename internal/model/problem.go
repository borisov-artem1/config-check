package model

import "fmt"

type Severity string

const (
	Low    Severity = "LOW"
	Medium Severity = "MEDIUM"
	High   Severity = "HIGH"
)

type Problem struct {
	Severity       Severity `json:"severity"`
	Rule           string   `json:"rule"`
	File           string   `json:"file,omitempty"`
	Path           string   `json:"path"`
	Message        string   `json:"message"`
	Recommendation string   `json:"recommendation"`
}

func (p Problem) String() string {
	prefix := p.Path
	if p.File != "" {
		prefix = p.File + ":" + p.Path
	}
	return fmt.Sprintf("[%s] %s: %s\n  Рекомендация: %s",
		p.Severity, prefix, p.Message, p.Recommendation)
}
