package report

import (
	"fmt"
	"io"

	"configcheck/internal/model"
)

func Write(w io.Writer, problems []model.Problem) {
	if len(problems) == 0 {
		fmt.Fprintln(w, "проблем не найдено")
		return
	}

	for _, p := range problems {
		fmt.Fprintf(w, "[%s] %s: %s\n  Рекомендация: %s\n",
			p.Severity, p.Path, p.Message, p.Recommendation)
	}
}
