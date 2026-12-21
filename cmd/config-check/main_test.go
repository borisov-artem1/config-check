package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runCLI(args []string, stdin string) (code int, stdout, stderr string) {
	var outBuf, errBuf bytes.Buffer
	code = run(args, strings.NewReader(stdin), &outBuf, &errBuf)
	return code, outBuf.String(), errBuf.String()
}

func TestParseArgs(t *testing.T) {
	cases := []struct {
		testName string
		testArgs []string
		want     options
		wantErr  bool
	}{
		{"file only", []string{"config.yaml"}, options{path: "config.yaml"}, false},
		{"silent short", []string{"-s", "config.yaml"}, options{path: "config.yaml", silent: true}, false},
		{"silent long", []string{"--silent", "config.yaml"}, options{path: "config.yaml", silent: true}, false},
		{"stdin", []string{"--stdin"}, options{stdin: true}, false},
		{"help", []string{"--help"}, options{help: true}, false},
		{"help skips validation", []string{"--help", "--stdin", "config.yaml"}, options{path: "config.yaml", stdin: true, help: true}, false},
		{"no args", nil, options{}, true},
		{"unknown flag", []string{"--unknown"}, options{}, true},
		{"stdin + file", []string{"--stdin", "config.yaml"}, options{stdin: true, path: "config.yaml"}, true},
		{"two files", []string{"a.yaml", "b.yaml"}, options{path: "a.yaml"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.testName, func(t *testing.T) {
			got, err := parseArgs(tc.testArgs)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err=%v, wantErr=%v", err, tc.wantErr)
			}
			if !tc.wantErr && got != tc.want {
				t.Errorf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestRunFile(t *testing.T) {
	cases := []struct {
		testName string
		testArgs []string
		wantCode int
		wantErr  string
	}{
		{"problems yaml", []string{filepath.Join("samples", "problems.yaml")}, 1, ""},
		{"problems silent", []string{"--silent", filepath.Join("samples", "problems.yaml")}, 0, ""},
		{"problems json", []string{filepath.Join("samples", "problems.json")}, 1, ""},
		{"invalid yaml", []string{filepath.Join("samples", "invalid.yaml")}, 2, "Ошибка разбора"},
		{"missing file", []string{filepath.Join("samples", "nope.yaml")}, 2, "Ошибка чтения файла"},
	}
	for _, tc := range cases {
		t.Run(tc.testName, func(t *testing.T) {
			code, _, stderr := runCLI(tc.testArgs, "")
			if code != tc.wantCode {
				t.Errorf("code=%d, want %d\nstderr: %s", code, tc.wantCode, stderr)
			}
			if tc.wantErr != "" && !strings.Contains(stderr, tc.wantErr) {
				t.Errorf("stderr не содержит %q:\n%s", tc.wantErr, stderr)
			}
		})
	}
}

func TestRunStdin(t *testing.T) {
	cases := []struct {
		testName string
		stdin    string
		wantCode int
		wantErr  string
	}{
		{"problems yaml", "tls: false\n", 1, ""},
		{"clean yaml", "log:\n  level: info\n", 0, ""},
		{"problems json", `{"log":{"level":"debug"}}`, 1, ""},
		{"invalid yaml", "foo: [unclosed", 2, "Ошибка разбора"},
	}
	for _, tc := range cases {
		t.Run(tc.testName, func(t *testing.T) {
			code, _, stderr := runCLI([]string{"--stdin"}, tc.stdin)
			if code != tc.wantCode {
				t.Errorf("code=%d, want %d\nstderr: %s", code, tc.wantCode, stderr)
			}
			if tc.wantErr != "" && !strings.Contains(stderr, tc.wantErr) {
				t.Errorf("stderr не содержит %q:\n%s", tc.wantErr, stderr)
			}
		})
	}
}

func TestRunHelp(t *testing.T) {
	code, stdout, stderr := runCLI([]string{"--help"}, "")
	if code != 0 {
		t.Errorf("code=%d, want 0", code)
	}
	if !strings.Contains(stdout, "configcheck") {
		t.Errorf("stdout не содержит usage:\n%s", stdout)
	}
	if stderr != "" {
		t.Errorf("ожидался пустой stderr, получено:\n%s", stderr)
	}
}

func TestRunProblemsReported(t *testing.T) {
	code, stdout, _ := runCLI([]string{filepath.Join("samples", "problems.yaml")}, "")
	if code != 1 {
		t.Fatalf("code=%d, want 1", code)
	}
	if stdout == "" {
		t.Errorf("ожидался непустой stdout при найденных проблемах")
	}
}

func TestRunArgsError(t *testing.T) {
	code, _, stderr := runCLI([]string{"--bmfdl"}, "")
	if code != 2 {
		t.Errorf("code=%d, want 2", code)
	}
	if !strings.Contains(stderr, "неизвестный флаг") {
		t.Errorf("stderr не содержит ошибку:\n%s", stderr)
	}
	if !strings.Contains(stderr, "configcheck") {
		t.Errorf("ожидался usage в stderr:\n%s", stderr)
	}
}

func TestRunFileCleanYAML(t *testing.T) {
	dir := t.TempDir()
	data, err := os.ReadFile(filepath.Join("samples", "clean.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "clean.yaml")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}

	code, _, stderr := runCLI([]string{path}, "")
	if code != 0 {
		t.Fatalf("code=%d, want 0, stderr=%s", code, stderr)
	}
}
