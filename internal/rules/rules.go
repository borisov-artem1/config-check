package rules

import (
	"fmt"
	"strings"

	"configcheck/internal/model"
)

type Rule interface {
	Name() string
	Check(root any) []model.Problem
}

type RuleFunc struct {
	name string
	fn   func(any) []model.Problem
}

func (rf RuleFunc) Name() string                   { return rf.name }
func (rf RuleFunc) Check(root any) []model.Problem { return rf.fn(root) }

func All() []Rule {
	return []Rule{
		debugRule{},
		passwordRule{},
		bindRule{},
		tlsRule{},
		permissionsRule{},
		weakAlgoRule{},
	}
}

var keyReplacer = strings.NewReplacer("-", "", " ", "", ".", "", "_", "")

func normalizeKey(key string) string {
	return keyReplacer.Replace(strings.ToLower(key))
}

func truthify(value any) bool {
	switch x := value.(type) {
	case bool:
		return x
	case string:
		s := strings.ToLower(strings.TrimSpace(x))
		return s == "true" || s == "1" || s == "yes" || s == "on"
	case int:
		return x != 0
	case float64:
		return x != 0
	default:
		return false
	}
}

func falsify(value any) bool {
	switch x := value.(type) {
	case bool:
		return !x
	case string:
		s := strings.ToLower(strings.TrimSpace(x))
		return s == "false" || s == "0" || s == "no" || s == "off"
	case int:
		return x == 0
	case float64:
		return x == 0
	default:
		return false
	}
}

type debugRule struct{}

func (debugRule) Name() string { return "debug-log" }
func (debugRule) Check(root any) []model.Problem {
	var problems []model.Problem
	Walk(root, func(n Node) {
		kn := normalizeKey(n.Key)

		if kn == "level" && strings.EqualFold(strings.TrimSpace(fmt.Sprint(n.Value)), "debug") {
			problems = append(problems, model.Problem{
				Severity:       model.Low,
				Rule:           "debug-log",
				Path:           n.Path,
				Message:        "логирование в debug режиме",
				Recommendation: "поменяйте режим на более избирательный (info+)",
			})
			return
		}

		if strings.Contains(kn, "debug") && truthify(n.Value) {
			problems = append(problems, model.Problem{
				Severity:       model.Low,
				Rule:           "debug-log",
				Path:           n.Path,
				Message:        "включен debug режим",
				Recommendation: "отключите debug-режим в конфигурации",
			})
		}
	})
	return problems
}

type passwordRule struct{}

func (passwordRule) Name() string { return "plaintext-password" }
func (passwordRule) Check(root any) []model.Problem {
	var problems []model.Problem
	Walk(root, func(n Node) {
		kn := normalizeKey(n.Key)
		if !strings.Contains(kn, "password") &&
			!strings.Contains(kn, "passwd") &&
			!strings.Contains(kn, "secret") &&
			kn != "pwd" &&
			kn != "secret" {
			return
		}

		if strings.Contains(kn, "file") || strings.Contains(kn, "path") ||
			strings.Contains(kn, "env") || strings.Contains(kn, "ref") {
			return
		}

		var s string
		switch v := n.Value.(type) {
		case string:
			s = strings.TrimSpace(v)
		case int, int8, int16, int32, int64,
			uint, uint8, uint16, uint32, uint64,
			float32, float64, bool:
			s = strings.TrimSpace(fmt.Sprint(v))

		default:
			return
		}

		if s == "" {
			return
		}

		if strings.HasPrefix(s, "$") || strings.HasPrefix(s, "env:") ||
			strings.HasPrefix(s, "{{") {
			return
		}
		problems = append(problems, model.Problem{
			Severity:       model.High,
			Rule:           "plaintext-password",
			Path:           n.Path,
			Message:        "пароль или секрет в открытом виде",
			Recommendation: "храните секреты в переменных окружения или в менеджере паролей/секретов",
		})
	})
	return problems
}

type bindRule struct{}

func (bindRule) Name() string { return "open-bind" }
func (bindRule) Check(root any) []model.Problem {
	var problems []model.Problem
	Walk(root, func(n Node) {
		s, ok := n.Value.(string)
		if !ok {
			return
		}

		kn := normalizeKey(n.Key)
		if !strings.Contains(kn, "host") &&
			!strings.Contains(kn, "bind") &&
			!strings.Contains(kn, "listen") &&
			!strings.Contains(kn, "addr") &&
			!strings.Contains(kn, "address") &&
			!strings.Contains(kn, "endpoint") {
			return
		}

		if s == "::" || s == "0.0.0.0" || s == "[::]" ||
			strings.Contains(s, "0.0.0.0") ||
			strings.Contains(s, "[::]") {
			problems = append(problems, model.Problem{
				Severity:       model.Medium,
				Rule:           "open-bind",
				Path:           n.Path,
				Message:        "адрес 0.0.0.0/:: не ограничивает интерфейс прослушивания",
				Recommendation: "Укажите конкретный интерфейс или ограничьте доступ сетевыми политиками",
			})
		}
	})
	return problems
}

type tlsRule struct{}

func (tlsRule) Name() string { return "tls-disabled" }
func (tlsRule) Check(root any) []model.Problem {
	var problems []model.Problem
	Walk(root, func(n Node) {
		kn := normalizeKey(n.Key)

		if (kn == "tls" || kn == "ssl" || kn == "tlsenabled" || kn == "sslenabled") &&
			falsify(n.Value) {
			problems = append(problems, model.Problem{
				Severity:       model.High,
				Rule:           "tls-disabled",
				Path:           n.Path,
				Message:        "TLS/SSL отключен",
				Recommendation: "включите TLS/SSL и используйте актуальные версии протокола"})
			return
		}

		if kn == "enabled" && len(n.Ancestors) > 0 {
			parent := normalizeKey(n.Ancestors[len(n.Ancestors)-1])
			if (parent == "tls" || parent == "ssl") && falsify(n.Value) {
				problems = append(problems, model.Problem{
					Severity:       model.High,
					Rule:           "tls-disabled",
					Path:           n.Path,
					Message:        "TLS/SSL отключен",
					Recommendation: "включите TLS/SSL и используйте актуальные версии протокола",
				})
				return
			}
		}

		if kn == "disabled" && len(n.Ancestors) > 0 {
			parent := normalizeKey(n.Ancestors[len(n.Ancestors)-1])
			if (parent == "tls" || parent == "ssl") && truthify(n.Value) {
				problems = append(problems, model.Problem{
					Severity:       model.High,
					Rule:           "tls-disabled",
					Path:           n.Path,
					Message:        "TLS/SSL отключен",
					Recommendation: "включите TLS/SSL и используйте актуальные версии протокола",
				})
				return
			}
		}

		if (strings.Contains(kn, "skipverify") || strings.Contains(kn, "insecure")) &&
			truthify(n.Value) {
			problems = append(problems, model.Problem{
				Severity:       model.High,
				Rule:           "tls-disabled",
				Path:           n.Path,
				Message:        "отключена проверка TLS-сертификата",
				Recommendation: "включите проверку сертификатов",
			})
			return
		}

		if strings.Contains(kn, "verify") && falsify(n.Value) {
			problems = append(problems, model.Problem{
				Severity:       model.High,
				Rule:           "tls-disabled",
				Path:           n.Path,
				Message:        "проверка TLS отключена",
				Recommendation: "включите проверку сертификатов.",
			})
		}
	})
	return problems
}

type permissionsRule struct{}

func (permissionsRule) Name() string { return "broad-permissions" }
func (permissionsRule) Check(root any) []model.Problem {
	var problems []model.Problem
	Walk(root, func(n Node) {
		kn := normalizeKey(n.Key)
		isUmask := strings.Contains(kn, "umask")
		isPermKey := strings.Contains(kn, "permission") ||
			strings.Contains(kn, "mode") ||
			strings.Contains(kn, "chmod") ||
			strings.Contains(kn, "rights") ||
			strings.Contains(kn, "access")

		if !isPermKey && !isUmask {
			return
		}

		raw := strings.ToLower(fmt.Sprint(n.Value))

		if isUmask {
			if raw == "0" || raw == "0000" || raw == "000" {
				problems = append(problems, model.Problem{
					Severity:       model.High,
					Rule:           "broad-permissions",
					Path:           n.Path,
					Message:        "umask 0000 — все создаваемые файлы получат права 0666",
					Recommendation: "установите umask не шире 0077.",
				})
			}
			return
		}

		bad := strings.Contains(raw, "777") ||
			strings.Contains(raw, "666") ||
			strings.Contains(raw, "0777") ||
			strings.Contains(raw, "0666") ||
			strings.Contains(raw, "rwxrwxrwx")

		if v, ok := n.Value.(int); ok && (v == 0777 || v == 0666) {
			bad = true
		}

		if bad {
			problems = append(problems, model.Problem{
				Severity:       model.High,
				Rule:           "broad-permissions",
				Path:           n.Path,
				Message:        "слишком широкие права доступа",
				Recommendation: "ограничьте права, используйте принцип наименьших привилегий.",
			})
		}
	})
	return problems
}

type weakAlgoRule struct{}

func (weakAlgoRule) Name() string { return "weak-algorithm" }

func (weakAlgoRule) Check(root any) []model.Problem {
	var problems []model.Problem
	Walk(root, func(n Node) {
		s, ok := n.Value.(string)
		if !ok {
			return
		}

		kn := normalizeKey(n.Key)
		if !strings.Contains(kn, "algorithm") &&
			!strings.Contains(kn, "algo") &&
			!strings.Contains(kn, "digest") &&
			!strings.Contains(kn, "cipher") &&
			!strings.Contains(kn, "hash") &&
			!strings.Contains(kn, "kdf") &&
			!strings.Contains(kn, "signature") &&
			!strings.Contains(kn, "protocol") {
			return
		}

		v := strings.ToLower(strings.TrimSpace(s))
		weakTokens := []string{
			"md5", "sha1", "sha-1", "des", "3des", "rc4",
			"blowfish", "sslv3", "ssl3", "tls1.0", "tls1.1",
			"tlsv1.0", "tlsv1.1",
		}
		for _, token := range weakTokens {
			if v == token || strings.Contains(v, token) {
				problems = append(problems, model.Problem{
					Severity:       model.High,
					Rule:           "weak-algorithm",
					Path:           n.Path,
					Message:        fmt.Sprintf("слишком слабый алгоритм - %s", s),
					Recommendation: "замените его на более безопасный: SHA-256+, AES-GCM, TLS 1.2+.",
				})
				return
			}
		}
		if v == "none" || v == "null" {
			problems = append(problems, model.Problem{
				Severity:       model.High,
				Rule:           "weak-algorithm",
				Path:           n.Path,
				Message:        fmt.Sprintf("небезопасный алгоритм - %s", s),
				Recommendation: "укажите безопасный алгоритм вместо none/null.",
			})
		}
	})
	return problems
}
