package rules

import (
	"fmt"
	"os"

	"configcheck/internal/model"
)

type FileRule interface {
	Name() string
	CheckFile(path string, info os.FileInfo) []model.Problem
}

func AllFileRules() []FileRule {
	return []FileRule{
		filePermissionRule{},
	}
}

type filePermissionRule struct{}

func (filePermissionRule) Name() string { return "config-file-permissions" }

func (filePermissionRule) CheckFile(path string, info os.FileInfo) []model.Problem {

	mode := info.Mode()

	if mode&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0 {
		return []model.Problem{{
			Severity:       model.High,
			Rule:           "config-file-permissions",
			Path:           path,
			Message:        fmt.Sprintf("на файле конфигурации установлены специальные биты (mode %04o)", mode.Perm()),
			Recommendation: fmt.Sprintf("уберите специальные биты: chmod u-s,g-s,o-t %q", path),
		}}
	}

	perm := mode.Perm()

	if perm&0o002 != 0 {
		return []model.Problem{{
			Severity:       model.High,
			Rule:           "config-file-permissions",
			Path:           path,
			Message:        fmt.Sprintf("файл конфигурации доступен на запись всем (mode %04o)", perm),
			Recommendation: fmt.Sprintf("ограничьте права: chmod 600 %q", path),
		}}
	}

	if perm&0o020 != 0 {
		return []model.Problem{{
			Severity:       model.Medium,
			Rule:           "config-file-permissions",
			Path:           path,
			Message:        fmt.Sprintf("файл конфигурации доступен на запись группе (mode %04o)", perm),
			Recommendation: fmt.Sprintf("ограничьте права: chmod 640 %q", path),
		}}
	}

	if perm&0o004 != 0 {
		return []model.Problem{{
			Severity:       model.Medium,
			Rule:           "config-file-permissions",
			Path:           path,
			Message:        fmt.Sprintf("файл конфигурации доступен на чтение всем (mode %04o)", perm),
			Recommendation: fmt.Sprintf("ограничьте права: chmod 600 или 640 %q", path),
		}}
	}

	return nil
}
