package rules

import (
	"os"
	"testing"
	"time"

	"configcheck/internal/model"
)

type fakeFileInfo struct {
	name string
	mode os.FileMode
	size int64
}

func (f fakeFileInfo) Name() string       { return f.name }
func (f fakeFileInfo) Size() int64        { return f.size }
func (f fakeFileInfo) Mode() os.FileMode  { return f.mode }
func (f fakeFileInfo) ModTime() time.Time { return time.Time{} }
func (f fakeFileInfo) IsDir() bool        { return false }
func (f fakeFileInfo) Sys() any           { return nil }

func TestFilePermissionRuleSafe(t *testing.T) {
	r := filePermissionRule{}
	if problems := r.CheckFile("/etc/app/config.yaml", fakeFileInfo{mode: 0o600}); len(problems) != 0 {
		t.Fatalf("ожидалось 0 проблем для 0600, получено: %+v", problems)
	}
}

func TestFilePermissionRuleWorldReadable(t *testing.T) {
	r := filePermissionRule{}
	problems := r.CheckFile("/etc/app/config.yaml", fakeFileInfo{mode: 0o644})
	if len(problems) != 1 {
		t.Fatalf("ожидалась 1 проблема для 0644, получено: %+v", problems)
	}
	if problems[0].Severity != model.Medium {
		t.Errorf("ожидалась MEDIUM, получено %s", problems[0].Severity)
	}
}

func TestFilePermissionRuleWorldWritable(t *testing.T) {
	r := filePermissionRule{}
	problems := r.CheckFile("/etc/app/config.yaml", fakeFileInfo{mode: 0o666})
	if len(problems) != 1 {
		t.Fatalf("ожидалась 1 проблема для 0666, получено: %+v", problems)
	}
	if problems[0].Severity != model.High {
		t.Errorf("ожидалась HIGH, получено %s", problems[0].Severity)
	}
}

func TestFilePermissionRuleSpecialBits(t *testing.T) {
	r := filePermissionRule{}
	mode := os.FileMode(0o600) | os.ModeSetuid
	problems := r.CheckFile("/etc/app/config.yaml", fakeFileInfo{mode: mode})
	if len(problems) != 1 {
		t.Fatalf("ожидалась 1 проблема для setuid, получено: %+v", problems)
	}
	if problems[0].Severity != model.High {
		t.Errorf("ожидалась HIGH, получено %s", problems[0].Severity)
	}
}
