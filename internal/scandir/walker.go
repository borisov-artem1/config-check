package scandir

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"configcheck/internal/analyzer"
	"configcheck/internal/config"
	"configcheck/internal/model"
)

type FileResult struct {
	Path     string
	Problems []model.Problem
	Err      error
}

var configExts = map[string]bool{
	".yaml": true,
	".yml":  true,
	".json": true,
}

func Walk(root string, a *analyzer.Analyzer) ([]FileResult, error) {
	var results []FileResult

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			results = append(results, FileResult{Path: path, Err: err})
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !configExts[strings.ToLower(filepath.Ext(path))] {
			return nil
		}

		data, readErr := os.ReadFile(path)
		if readErr != nil {
			results = append(results, FileResult{Path: path, Err: readErr})
			return nil
		}

		cfg, parseErr := config.Parse(data, config.FormatFromPath(path))
		if parseErr != nil {
			results = append(results, FileResult{Path: path, Err: parseErr})
			return nil
		}

		problems := a.AnalyzeFile(path, cfg)
		for i := range problems {
			problems[i].File = path
		}

		results = append(results, FileResult{Path: path, Problems: problems})
		return nil
	})
	if err != nil {
		return results, err
	}
	return results, nil
}
