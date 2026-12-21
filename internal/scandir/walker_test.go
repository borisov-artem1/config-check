package scandir

import (
	"os"
	"path/filepath"
	"testing"

	"configcheck/internal/analyzer"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestWalkFindsProblemsRecursively(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.yaml"), "log:\n  level: debug\n")
	write(t, filepath.Join(dir, "b.json"), `{"database":{"password":"secret"}}`)
	write(t, filepath.Join(dir, "sub", "c.yaml"), "log:\n  level: info\n")
	write(t, filepath.Join(dir, "README.md"), "not a config")

	results, err := Walk(dir, analyzer.NewDefault())
	if err != nil {
		t.Fatal(err)
	}

	byFile := map[string]int{}
	for _, r := range results {
		if r.Err != nil {
			t.Errorf("неожиданная ошибка %s: %v", r.Path, r.Err)
		}
		byFile[filepath.Base(r.Path)] = len(r.Problems)
	}

	if byFile["a.yaml"] == 0 {
		t.Errorf("ожидались проблемы в a.yaml")
	}
	if byFile["b.json"] == 0 {
		t.Errorf("ожидались проблемы в b.json")
	}
	if byFile["c.yaml"] != 0 {
		t.Errorf("ожидалось 0 проблем в c.yaml, получено %d", byFile["c.yaml"])
	}
	if _, ok := byFile["README.md"]; ok {
		t.Errorf("README.md не должен анализироваться")
	}
}

func TestWalkReportsParseErrors(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "bad.yaml"), ":\n:\n:")

	results, err := Walk(dir, analyzer.NewDefault())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Err == nil {
		t.Fatalf("ожидалась ошибка разбора, получено: %+v", results)
	}
}

func TestWalkPopulatesFileField(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.yaml"), "log:\n  level: debug\n")

	results, err := Walk(dir, analyzer.NewDefault())
	if err != nil {
		t.Fatal(err)
	}
	if len(results) == 0 || len(results[0].Problems) == 0 {
		t.Fatal("ожидались проблемы")
	}
	if results[0].Problems[0].File == "" {
		t.Fatalf("поле File должно быть заполнено: %+v", results[0].Problems[0])
	}
}
