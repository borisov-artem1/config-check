package main

import (
	grpc_server "configcheck/internal/grpc-server"
	"context"
	"errors"
	"fmt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	pb "configcheck/api/gen/configcheck/v1"
	"configcheck/internal/analyzer"
	"configcheck/internal/config"
	"configcheck/internal/http-server"
	"configcheck/internal/report"
	"configcheck/internal/scandir"
)

type options struct {
	path   string
	dir    string
	silent bool
	stdin  bool
	help   bool
	http   string
	grpc   string
}

func parseArgs(args []string) (options, error) {
	var o options

	for i := 0; i < len(args); i++ {
		a := args[i]

		switch {
		case a == "-s" || a == "--silent":
			o.silent = true

		case a == "--stdin":
			o.stdin = true

		case a == "-h" || a == "--help":
			o.help = true

		case a == "--http":
			v, ni, err := takeValue(args, i, "--http")
			if err != nil {
				return o, err
			}
			o.http, i = v, ni

		case strings.HasPrefix(a, "--http="):
			o.http = strings.TrimPrefix(a, "--http=")

		case a == "--grpc":
			v, ni, err := takeValue(args, i, "--grpc")
			if err != nil {
				return o, err
			}
			o.grpc, i = v, ni

		case strings.HasPrefix(a, "--grpc="):
			o.grpc = strings.TrimPrefix(a, "--grpc=")

		case a == "--dir":
			v, ni, err := takeValue(args, i, "--dir")
			if err != nil {
				return o, err
			}
			o.dir, i = v, ni

		case strings.HasPrefix(a, "--dir="):
			o.dir = strings.TrimPrefix(a, "--dir=")

		case strings.HasPrefix(a, "-"):
			return o, fmt.Errorf("неизвестный флаг %q", a)

		default:
			if o.path != "" {
				return o, fmt.Errorf("ожидается один путь к файлу")
			}
			o.path = a
		}
	}

	if o.help {
		return o, nil
	}

	modes := 0
	if o.http != "" {
		modes++
	}
	if o.grpc != "" {
		modes++
	}
	if o.dir != "" {
		modes++
	}
	if o.stdin {
		modes++
	}
	if o.path != "" {
		modes++
	}
	if modes == 0 {
		return o, fmt.Errorf("укажите файл, --stdin, --dir, --http или --grpc")
	}
	if modes > 1 {
		return o, fmt.Errorf("режимы взаимоисключающие: файл, --stdin, --dir, --http, --grpc")
	}
	return o, nil
}

func takeValue(args []string, i int, flag string) (string, int, error) {
	if i+1 >= len(args) || args[i+1] == "" {
		return "", i, fmt.Errorf("флаг %s требует значение", flag)
	}
	return args[i+1], i + 1, nil
}

func usage(w io.Writer) {
	fmt.Fprint(w,
		`configcheck — анализ небезопасных настроек конфигурации

Использование:
  configcheck [флаги] <файл>
  configcheck --stdin [флаги] < config.yaml
  configcheck --dir <каталог>
  configcheck --http  <addr>
  configcheck --grpc  <addr>

Флаги:
  -s, --silent      не завершаться с ошибкой при найденных проблемах
      --stdin       читать конфигурацию из stdin
      --dir <path>  рекурсивный анализ каталога, анализируются только .yaml, .yml, .json
      --http <addr> HTTP-сервер с REST API
      --grpc <addr> gRPC-сервер
  -h, --help        показать помощь

Коды возврата:
  0 — проблем нет, либо --silent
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

	switch {
	case o.http != "":
		return runHTTP(o.http)
	case o.grpc != "":
		return runGRPC(o.grpc)
	case o.dir != "":
		return runDir(o.dir, o.silent, stdout, stderr)
	case o.stdin:
		return runStdin(o.silent, stdin, stdout, stderr)
	default:
		return runFile(o.path, o.silent, stdout, stderr)
	}
}

func runFile(path string, silent bool, stdout, stderr io.Writer) int {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(stderr, "Ошибка чтения файла:", err)
		return 2
	}
	root, err := config.Parse(data, config.FormatFromPath(path))
	if err != nil {
		fmt.Fprintln(stderr, "Ошибка разбора:", err)
		return 2
	}
	problems := analyzer.NewDefault().AnalyzeFile(path, root)
	report.Write(stdout, problems)
	if len(problems) > 0 && !silent {
		return 1
	}
	return 0
}

func runStdin(silent bool, stdin io.Reader, stdout, stderr io.Writer) int {
	data, err := io.ReadAll(stdin)
	if err != nil {
		fmt.Fprintln(stderr, "Ошибка чтения stdin:", err)
		return 2
	}
	root, err := config.ParseAuto(data)
	if err != nil {
		fmt.Fprintln(stderr, "Ошибка разбора:", err)
		return 2
	}
	problems := analyzer.NewDefault().Analyze(root)
	report.Write(stdout, problems)
	if len(problems) > 0 && !silent {
		return 1
	}
	return 0
}

func runDir(root string, silent bool, stdout, stderr io.Writer) int {
	results, err := scandir.Walk(root, analyzer.NewDefault())
	if err != nil {
		fmt.Fprintln(stderr, "Ошибка обхода:", err)
		return 2
	}

	filesChecked, totalProblems, parseErrors := 0, 0, 0
	for _, r := range results {
		if r.Err != nil {
			fmt.Fprintf(stderr, "Ошибка %s: %v\n", r.Path, r.Err)
			parseErrors++
			continue
		}
		filesChecked++
		if len(r.Problems) == 0 {
			continue
		}
		totalProblems += len(r.Problems)
		fmt.Fprintf(stdout, "\n=== %s ===\n", r.Path)
		report.Write(stdout, r.Problems)
	}

	fmt.Fprintf(stdout, "\nПроверено файлов: %d, найдено проблем: %d, ошибок: %d\n",
		filesChecked, totalProblems, parseErrors)

	if parseErrors > 0 {
		return 2
	}
	if totalProblems > 0 && !silent {
		return 1
	}
	return 0
}

func runHTTP(addr string) int {
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           http_server.New(analyzer.NewDefault()).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdownCtx)
	}()

	fmt.Fprintf(os.Stderr, "HTTP-сервер запущен на %s\n", addr)
	if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, "Ошибка HTTP-сервера:", err)
		return 2
	}
	return 0
}

func runGRPC(addr string) int {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка listen:", err)
		return 2
	}

	s := grpc.NewServer()
	pb.RegisterConfigCheckServer(s, grpc_server.New(analyzer.NewDefault()))
	reflection.Register(s)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		s.GracefulStop()
	}()

	fmt.Fprintf(os.Stderr, "gRPC-сервер запущен на %s\n", addr)
	if err := s.Serve(lis); err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка gRPC-сервера:", err)
		return 2
	}
	return 0
}
