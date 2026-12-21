package report

import (
	"fmt"
	"io"

	"configcheck/internal/model"
)

func Write(w io.Writer, problems []model.Problem) {
	if len(problems) == 0 {
		fmt.Fprintln(w, "Проблем не найдено.")
		return
	}
	for _, p := range problems {
		prefix := p.Path
		if p.File != "" {
			prefix = p.File + ":" + p.Path
		}
		fmt.Fprintf(w, "[%s] %s: %s\n  Рекомендация: %s\n",
			p.Severity, prefix, p.Message, p.Recommendation)
	}
}
