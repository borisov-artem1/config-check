package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"configcheck/internal/analyzer"
	"configcheck/internal/config"
	"configcheck/internal/report"
)

type options struct {
	path   string
	silent bool
	stdin  bool
	help   bool
}

func parseArgs(args []string) (options, error) {
	var o options
	for _, arg := range args {
		switch arg {
		case "-s", "--silent":
			o.silent = true
		case "--stdin":
			o.stdin = true
		case "-h", "--help":
			o.help = true
		default:
			if strings.HasPrefix(arg, "-") {
				return o, fmt.Errorf("неизвестный флаг %q", arg)
			}

			if o.path != "" {
				return o, fmt.Errorf("ожидается один путь к файлу")
			}
			o.path = arg
		}
	}
	if o.help {
		return o, nil
	}

	if o.stdin && o.path != "" {
		return o, fmt.Errorf("--stdin нельзя использовать вместе с путём к файлу")
	}

	if !o.stdin && o.path == "" {
		return o, fmt.Errorf("путь к файлу не задан")
	}

	return o, nil
}

func usage(w io.Writer) {
	fmt.Fprint(w,
		`configcheck — анализ небезопасных настроек конфигурации

Использование:
  configcheck [флаги] <путь-к-файлу>
  configcheck --stdin [флаги] < config.yaml

Флаги:
  -s, --silent   не завершаться с ошибкой при найденных проблемах
      --stdin    читать конфигурацию из stdin
  -h, --help     показать помощь

Коды возврата:
  0 — проблем нет или указан --silent
  1 — найдены проблемы
  2 — ошибка аргументов/чтения/разбора
`)
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	o, err := parseArgs(args)

	if err != nil {
		fmt.Fprintln(stderr, "Ошибка: ", err)
		usage(stderr)
		return 2
	}
	if o.help {
		usage(stdout)
		return 0
	}

	var root any

	if o.stdin {
		data, err := io.ReadAll(stdin)
		if err != nil {
			fmt.Fprintln(stderr, "Ошибка чтения стандартного потока ввода: ", err)
			return 2
		}

		root, err = config.ParseAuto(data)
		if err != nil {
			fmt.Fprintln(stderr, "Ошибка разбора: ", err)
			return 2
		}
	} else {
		data, err := os.ReadFile(o.path)
		if err != nil {
			fmt.Fprintln(stderr, "Ошибка чтения файла: ", err)
			return 2
		}

		root, err = config.Parse(data, config.FormatFromPath(o.path))
		if err != nil {
			fmt.Fprintln(stderr, "Ошибка разбора: ", err)
			return 2
		}
	}

	problems := analyzer.NewDefault().Analyze(root)
	report.Write(stdout, problems)

	if len(problems) > 0 && !o.silent {
		return 1
	}
	return 0
}
