package analyzer

import (
	"os"
	"path/filepath"
	"testing"

	"configcheck/internal/config"
	"configcheck/internal/model"
)

func hasRule(problems []model.Problem, rule string) bool {
	for _, p := range problems {
		if p.Rule == rule {
			return true
		}
	}
	return false
}

func analyze(t *testing.T, data []byte, format string) []model.Problem {
	root, err := config.Parse(data, format)

	if err != nil {
		t.Fatal(err)
	}
	return NewDefault().Analyze(root)
}

type testCase struct {
	testName    string
	testData    string
	hasProblems bool
}

func TestDebugYaml(t *testing.T) {
	cases := []testCase{
		{
			testName: "level debug в корневом log",
			testData: `
version: "2.0"
log:
  output: stdout
  format: json
  level: debug
`,
			hasProblems: true,
		},
		{
			testName: "флаг debug=true в корне",
			testData: `
service:
  name: payments
  version: 1.4.2
debug: true
timeouts:
  read: 5s
  write: 10s
`,
			hasProblems: true,
		},
		{
			testName: "флаг debug=false",
			testData: `
service:
  name: payments
  version: 1.4.2
debug: false
timeouts:
  read: 5s
  write: 10s
`,
			hasProblems: false,
		},
		{
			testName: "debug на большой глубине",
			testData: `
application:
  observability:
    logging:
      drivers:
        primary:
          type: console
          level: debug
        fallback:
          type: file
          path: /var/log/app.log
          level: warn
`,
			hasProblems: true,
		},
		{
			testName: "info — не проблема",
			testData: `
log:
  output: stderr
  format: text
  level: info
`,
			hasProblems: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.testName, func(t *testing.T) {
			problems := analyze(t, []byte(tc.testData), "yaml")
			if got := hasRule(problems, "debug-log"); got != tc.hasProblems {
				t.Errorf("debug-log: want=%v got=%v, проблемы: %+v", tc.hasProblems, got, problems)
			}
		})
	}
}

func TestDebugJson(t *testing.T) {
	cases := []testCase{
		{
			testName: "level debug в log",
			testData: `{
  "version": "2.0",
  "log": {
    "output": "stdout",
    "format": "json",
    "level": "debug"
  }
}`,
			hasProblems: true,
		},
		{
			testName: "debug=true в корне",
			testData: `{
  "service": {
    "name": "payments",
    "version": "1.4.2"
  },
  "debug": true,
  "timeouts": {
    "read": "5s",
    "write": "10s"
  }
}`,
			hasProblems: true,
		},
		{
			testName: "debug=false",
			testData: `{
  "service": {
    "name": "payments"
  },
  "debug": false
}`,
			hasProblems: false,
		},
		{
			testName: "debug на глубине",
			testData: `{
  "application": {
    "observability": {
      "logging": {
        "level": "debug",
        "sinks": ["stdout", "file"]
      }
    }
  }
}`,
			hasProblems: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.testName, func(t *testing.T) {
			problems := analyze(t, []byte(tc.testData), "json")
			if got := hasRule(problems, "debug-log"); got != tc.hasProblems {
				t.Errorf("debug-log: want=%v got=%v, проблемы: %+v", tc.hasProblems, got, problems)
			}
		})
	}
}

func TestPasswordYaml(t *testing.T) {
	cases := []testCase{
		{
			testName: "database.password в открытом виде",
			testData: `
database:
  host: db.internal
  port: 5432
  user: app
  password: supersecret123
`,
			hasProblems: true,
		},
		{
			testName: "пароль во вложенной структуре",
			testData: `
services:
  auth:
    storage:
      postgres:
        dsn: postgres://auth@db/auth
        password: "P@ssw0rd!"
`,
			hasProblems: true,
		},
		{
			testName: "password из переменной окружения",
			testData: `
database:
  host: db.internal
  user: app
  password: ${DB_PASSWORD}
`,
			hasProblems: false,
		},
		{
			testName: "password из секрета",
			testData: `
database:
  host: db.internal
  user: app
  password: "{{ vault://secret/db/password }}"
`,
			hasProblems: false,
		},
		{
			testName: "password_file",
			testData: `
database:
  host: db.internal
  user: app
  password_file: /run/secrets/db_password
`,
			hasProblems: false,
		},
		{
			testName: "api_secret во вложенной интеграции",
			testData: `
integrations:
  billing:
    endpoint: https://example.com/api
    api_secret: "sk_live_51H..."
`,
			hasProblems: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.testName, func(t *testing.T) {
			problems := analyze(t, []byte(tc.testData), "yaml")
			if got := hasRule(problems, "plaintext-password"); got != tc.hasProblems {
				t.Errorf("plaintext-password: want=%v got=%v, проблемы: %+v", tc.hasProblems, got, problems)
			}
		})
	}
}

func TestPasswordJson(t *testing.T) {
	cases := []testCase{
		{
			testName: "database.password в открытом виде",
			testData: `{
  "database": {
    "host": "db.internal",
    "port": 5432,
    "user": "app",
    "password": "supersecret123"
  }
}`,
			hasProblems: true,
		},
		{
			testName: "password из переменной окружения",
			testData: `{
  "database": {
    "host": "db.internal",
    "user": "app",
    "password": "${DB_PASSWORD}"
  }
}`,
			hasProblems: false,
		},
		{
			testName: "пустой пароль",
			testData: `{
  "database": {
    "host": "db.internal",
    "user": "app",
    "password": ""
  }
}`,
			hasProblems: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.testName, func(t *testing.T) {
			problems := analyze(t, []byte(tc.testData), "json")
			if got := hasRule(problems, "plaintext-password"); got != tc.hasProblems {
				t.Errorf("plaintext-password: want=%v got=%v, проблемы: %+v", tc.hasProblems, got, problems)
			}
		})
	}
}

func TestOpenBindYaml(t *testing.T) {
	cases := []testCase{
		{
			testName: "server.host = 0.0.0.0",
			testData: `
server:
  host: 0.0.0.0
  port: 8080
  read_timeout: 5s
`,
			hasProblems: true,
		},
		{
			testName: "IPv6 wildcard",
			testData: `
server:
  host: "::"
  port: 8443
`,
			hasProblems: true,
		},
		{
			testName: "bind на конкретный интерфейс",
			testData: `
server:
  host: 10.0.0.5
  port: 8080
`,
			hasProblems: false,
		},
		{
			testName: "loopback",
			testData: `
server:
  host: 127.0.0.1
  port: 8080
`,
			hasProblems: false,
		},
		{
			testName: "wildcard в строке listen",
			testData: `
server:
  listen: "0.0.0.0:8080"
  tls:
    enabled: true
`,
			hasProblems: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.testName, func(t *testing.T) {
			problems := analyze(t, []byte(tc.testData), "yaml")
			if got := hasRule(problems, "open-bind"); got != tc.hasProblems {
				t.Errorf("open-bind: want=%v got=%v, проблемы: %+v", tc.hasProblems, got, problems)
			}
		})
	}
}

func TestOpenBindJson(t *testing.T) {
	cases := []testCase{
		{
			testName: "server.host = 0.0.0.0",
			testData: `{
  "server": {
    "host": "0.0.0.0",
    "port": 8080,
    "read_timeout": "5s"
  }
}`,
			hasProblems: true,
		},
		{
			testName: "loopback",
			testData: `{
  "server": {
    "host": "127.0.0.1",
    "port": 8080
  }
}`,
			hasProblems: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.testName, func(t *testing.T) {
			problems := analyze(t, []byte(tc.testData), "json")
			if got := hasRule(problems, "open-bind"); got != tc.hasProblems {
				t.Errorf("open-bind: want=%v got=%v, проблемы: %+v", tc.hasProblems, got, problems)
			}
		})
	}
}

func TestTLSYaml(t *testing.T) {
	cases := []testCase{
		{
			testName: "tls.enabled=false",
			testData: `
server:
  host: 127.0.0.1
  port: 8443
  tls:
    enabled: false
    cert_file: /etc/ssl/cert.pem
    key_file: /etc/ssl/key.pem
`,
			hasProblems: true,
		},
		{
			testName: "tls.enabled=true",
			testData: `
server:
  host: 127.0.0.1
  port: 8443
  tls:
    enabled: true
    cert_file: /etc/ssl/cert.pem
    key_file: /etc/ssl/key.pem
`,
			hasProblems: false,
		},
		{
			testName: "insecure_skip_verify=true",
			testData: `
server:
  host: 127.0.0.1
  port: 8443
  tls:
    enabled: true
    insecure_skip_verify: true
`,
			hasProblems: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.testName, func(t *testing.T) {
			problems := analyze(t, []byte(tc.testData), "yaml")
			if got := hasRule(problems, "tls-disabled"); got != tc.hasProblems {
				t.Errorf("tls-disabled: want=%v got=%v, проблемы: %+v", tc.hasProblems, got, problems)
			}
		})
	}
}

func TestTLSJson(t *testing.T) {
	cases := []testCase{
		{
			testName: "tls.enabled=false",
			testData: `{
  "server": {
    "host": "127.0.0.1",
    "port": 8443,
    "tls": {
      "enabled": false,
      "cert_file": "/etc/ssl/cert.pem"
    }
  }
}`,
			hasProblems: true,
		},
		{
			testName: "tls.enabled=true",
			testData: `{
  "server": {
    "host": "127.0.0.1",
    "port": 8443,
    "tls": {
      "enabled": true,
      "cert_file": "/etc/ssl/cert.pem",
      "key_file": "/etc/ssl/key.pem"
    }
  }
}`,
			hasProblems: false,
		},
		{
			testName: "insecure_skip_verify=true",
			testData: `{
  "server": {
    "tls": {
      "enabled": true,
      "insecure_skip_verify": true
    }
  }
}`,
			hasProblems: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.testName, func(t *testing.T) {
			problems := analyze(t, []byte(tc.testData), "json")
			if got := hasRule(problems, "tls-disabled"); got != tc.hasProblems {
				t.Errorf("tls-disabled: want=%v got=%v, проблемы: %+v", tc.hasProblems, got, problems)
			}
		})
	}
}

func TestPermissionsYaml(t *testing.T) {
	cases := []testCase{
		{
			testName: "mode 0777",
			testData: `
storage:
  path: /var/lib/app
  mode: "0777"
`,
			hasProblems: true,
		},
		{
			testName: "mode 0666",
			testData: `
storage:
  path: /var/lib/app
  mode: "0666"
`,
			hasProblems: true,
		},
		{
			testName: "mode 0640",
			testData: `
storage:
  path: /var/lib/app
  mode: "0640"
`,
			hasProblems: false,
		},
		{
			testName: "mode 0600",
			testData: `
secrets:
  path: /run/secrets/token
  mode: "0600"
`,
			hasProblems: false,
		},
		{
			testName: "umask 0000",
			testData: `
process:
  user: app
  group: app
  umask: "0000"
`,
			hasProblems: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.testName, func(t *testing.T) {
			problems := analyze(t, []byte(tc.testData), "yaml")
			if got := hasRule(problems, "broad-permissions"); got != tc.hasProblems {
				t.Errorf("broad-permissions: want=%v got=%v, проблемы: %+v", tc.hasProblems, got, problems)
			}
		})
	}
}

func TestPermissionsJson(t *testing.T) {
	cases := []testCase{
		{
			testName: "mode 0777",
			testData: `{
  "storage": {
    "path": "/var/lib/app",
    "mode": "0777"
  }
}`,
			hasProblems: true,
		},
		{
			testName: "mode 0640",
			testData: `{
  "storage": {
    "path": "/var/lib/app",
    "mode": "0640"
  }
}`,
			hasProblems: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.testName, func(t *testing.T) {
			problems := analyze(t, []byte(tc.testData), "json")
			if got := hasRule(problems, "broad-permissions"); got != tc.hasProblems {
				t.Errorf("broad-permissions: want=%v got=%v, проблемы: %+v", tc.hasProblems, got, problems)
			}
		})
	}
}

func TestWeakAlgoYaml(t *testing.T) {
	cases := []testCase{
		{
			testName: "MD5 в digest-algorithm",
			testData: `
version: 2.2
storage:
  digest-algorithm: MD5
  compression: gzip
`,
			hasProblems: true,
		},
		{
			testName: "SHA1 в algorithm",
			testData: `
signing:
  algorithm: SHA1
  key_file: /etc/signing/key.pem
`,
			hasProblems: true,
		},
		{
			testName: "RC4 в cipher",
			testData: `
server:
  tls:
    cipher: RC4
    enabled: true
`,
			hasProblems: true,
		},
		{
			testName: "DES-CBC3-SHA в cipher_suite",
			testData: `
tls:
  cipher_suite: DES-CBC3-SHA
  min_version: TLSv1.0
`,
			hasProblems: true,
		},
		{
			testName: "SHA256",
			testData: `
storage:
  digest-algorithm: SHA256
  compression: zstd
`,
			hasProblems: false,
		},
		{
			testName: "bcrypt",
			testData: `
auth:
  password_hash: bcrypt
  cost: 12
`,
			hasProblems: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.testName, func(t *testing.T) {
			problems := analyze(t, []byte(tc.testData), "yaml")
			if got := hasRule(problems, "weak-algorithm"); got != tc.hasProblems {
				t.Errorf("weak-algorithm: want=%v got=%v, проблемы: %+v", tc.hasProblems, got, problems)
			}
		})
	}
}

func TestWeakAlgoJson(t *testing.T) {
	cases := []testCase{
		{
			testName: "MD5",
			testData: `{
  "version": "2.2",
  "storage": {
    "digest-algorithm": "MD5",
    "compression": "gzip"
  }
}`,
			hasProblems: true,
		},
		{
			testName: "SHA1",
			testData: `{
  "signing": {
    "algorithm": "SHA1",
    "key_file": "/etc/signing/key.pem"
  }
}`,
			hasProblems: true,
		},
		{
			testName: "SHA256",
			testData: `{
  "storage": {
    "digest-algorithm": "SHA256"
  }
}`,
			hasProblems: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.testName, func(t *testing.T) {
			problems := analyze(t, []byte(tc.testData), "json")
			if got := hasRule(problems, "weak-algorithm"); got != tc.hasProblems {
				t.Errorf("weak-algorithm: want=%v got=%v, проблемы: %+v", tc.hasProblems, got, problems)
			}
		})
	}
}

func TestInsecureYaml(t *testing.T) {
	data := `
app:
  name: billing
  version: 1.7.0
  environment: production

server:
  host: 0.0.0.0
  port: 8080
  read_timeout: 10s
  write_timeout: 15s
  tls:
    enabled: false

log:
  output: stdout
  level: debug
  format: json

database:
  host: db.internal
  port: 5432
  user: billing
  password: hunter2
  pool:
    max_open: 25
    max_idle: 5

storage:
  path: /var/lib/billing
  mode: "0777"
  digest-algorithm: MD5

integrations:
  payment_gateway:
    url: https://example.com
    api_secret: "sk_live_abcdef"
    timeout: 30s
`
	problems := analyze(t, []byte(data), "yaml")

	wantRules := []string{
		"debug-log",
		"plaintext-password",
		"open-bind",
		"tls-disabled",
		"broad-permissions",
		"weak-algorithm",
	}
	for _, rule := range wantRules {
		if !hasRule(problems, rule) {
			t.Errorf("ожидалось правило %s, проблемы: %+v", rule, problems)
		}
	}
}

func TestSecureYaml(t *testing.T) {
	data := `
app:
  name: billing
  version: 1.7.0
  environment: production

server:
  host: 127.0.0.1
  port: 8443
  read_timeout: 10s
  write_timeout: 15s
  tls:
    enabled: true
    cert_file: /etc/ssl/billing.crt
    key_file: /etc/ssl/billing.key

log:
  output: stderr
  level: info
  format: json

database:
  host: db.internal
  port: 5432
  user: billing
  password: ${DB_PASSWORD}
  pool:
    max_open: 25
    max_idle: 5

storage:
  path: /var/lib/billing
  mode: "0640"
  digest-algorithm: SHA256

integrations:
  payment_gateway:
    url: https://example.com
    api_secret: ${PAYMENT_GATEWAY_SECRET}
    timeout: 30s
`
	problems := analyze(t, []byte(data), "yaml")
	if len(problems) != 0 {
		t.Fatalf("ожидалось 0 проблем, получено: %+v", problems)
	}
}

func TestInsecureJson(t *testing.T) {
	data := `{
  "app": {
    "name": "billing",
    "version": "1.7.0",
    "environment": "production"
  },
  "server": {
    "host": "0.0.0.0",
    "port": 8080,
    "read_timeout": "10s",
    "write_timeout": "15s",
    "tls": {
      "enabled": false
    }
  },
  "log": {
    "output": "stdout",
    "level": "debug",
    "format": "json"
  },
  "database": {
    "host": "db.internal",
    "port": 5432,
    "user": "billing",
    "password": "hunter2",
    "pool": {
      "max_open": 25,
      "max_idle": 5
    }
  },
  "storage": {
    "path": "/var/lib/billing",
    "mode": "0777",
    "digest-algorithm": "MD5"
  },
  "integrations": {
    "payment_gateway": {
      "url": "https://example.com",
      "api_secret": "sk_live_abcdef",
      "timeout": "30s"
    }
  }
}`
	problems := analyze(t, []byte(data), "json")

	wantRules := []string{
		"debug-log",
		"plaintext-password",
		"open-bind",
		"tls-disabled",
		"broad-permissions",
		"weak-algorithm",
	}
	for _, rule := range wantRules {
		if !hasRule(problems, rule) {
			t.Errorf("ожидалось правило %s, проблемы: %+v", rule, problems)
		}
	}
}

func TestSecureJson(t *testing.T) {
	data := `{
  "app": {
    "name": "billing",
    "version": "1.7.0",
    "environment": "production"
  },
  "server": {
    "host": "127.0.0.1",
    "port": 8443,
    "tls": {
      "enabled": true,
      "cert_file": "/etc/ssl/billing.crt",
      "key_file": "/etc/ssl/billing.key"
    }
  },
  "log": {
    "output": "stderr",
    "level": "info",
    "format": "json"
  },
  "database": {
    "host": "db.internal",
    "user": "billing",
    "password": "${DB_PASSWORD}"
  },
  "storage": {
    "mode": "0640",
    "digest-algorithm": "SHA256"
  }
}`
	problems := analyze(t, []byte(data), "json")
	if len(problems) != 0 {
		t.Fatalf("ожидалось 0 проблем, получено: %+v", problems)
	}
}

func TestAnalyzeFileChecksPermissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte("log:\n  level: info\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	root, err := config.Parse([]byte("log:\n  level: info\n"), "yaml")
	if err != nil {
		t.Fatal(err)
	}

	if problems := NewDefault().AnalyzeFile(path, root); len(problems) != 0 {
		t.Fatalf("ожидалось 0 проблем для 0600, получено: %+v", problems)
	}

	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	if problems := NewDefault().AnalyzeFile(path, root); len(problems) == 0 {
		t.Fatal("ожидалась проблема для 0644")
	}
}
