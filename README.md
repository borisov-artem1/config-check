# configcheck

Утилита на Go для анализа конфигураций веб-приложений (yaml/json) и выявления потенциально опасных настроек: включённого debug-режима, паролей в открытом виде, привязки к `0.0.0.0`, отключённого TLS, слишком широких прав доступа, устаревших алгоритмов.


## Требования

- Go **1.27**.
- Для сборки gRPC-части - [`buf`](https://buf.build/docs/installation) (`go install github.com/bufbuild/buf/cmd/buf@latest`).
- Для ручной проверки gRPC - опционально [`grpcurl`](https://github.com/fullstorydev/grpcurl).

Внешние зависимости:

- `gopkg.in/yaml.v3` - разбор YAML;
- `google.golang.org/grpc`, `google.golang.org/protobuf` - gRPC-сервер и сгенерированный код.

Логика правил реализована только на стандартной библиотеке - сторонние анализаторы конфигураций не используются.

## Сборка и запуск

```bash
# Сгенерировать protobuf-код
buf generate

# Подтянуть зависимости
go mod tidy

# Собрать
go build -o configcheck ./cmd/configcheck

# Запустить
./configcheck path/to/config.yaml
```

Или:

```bash
go run ./cmd/configcheck path/to/config.yaml
```

в cmd/config-check/samples лежат примеры для быстрой проверки.

## Режимы работы

Одновременно можно указать только один из источник конфигурации - файл, `--stdin`, `--dir`, `--http` или `--grpc`.

### Анализ одного файла

```bash
configcheck config.yaml
configcheck config.json
configcheck -s config.yaml
```

Путь передаётся позиционным аргументом. Флаги можно указывать до или после пути.

Дополнительно к содержимому проверяются права доступа к самому файлу через `os.Stat`.

### Чтение из stdin
При чтении из stdin расширения нет - формат определяется по содержимому: если первый непробельный символ `{` или `[`, пробуется JSON, иначе YAML. При ошибке одного парсера пробуется второй.
Проверка прав через `os.Stat` в этом режиме не происходит так как файла нет.

запускать можно так:
```bash
cat config.yaml | configcheck --stdin
configcheck --stdin < config.json
```

### Рекурсивный анализ каталога

```bash
configcheck --dir ./cmd
configcheck --dir ./cmd --silent
```

Обходит каталог рекурсивно, анализирует файлы только с расширениями `.yaml`, `.yml`, `.json`, другие файлы пропускаются.

Ошибки чтения или разбора отдельного файла выводятся в `stderr` и не прерывают обход остальных файлов.

### HTTP-сервер с REST API

запускается так:
```bash
configcheck --http :8080
```

Эндпоинты:

- `POST /check` - принимает содержимое конфигурации yaml/json в теле запроса, возвращает JSON-массив проблем;
- `GET /health` - `200 OK` с телом `{"status":"ok"}`.

Пример запроса:

```bash
curl -s -X POST http://localhost:8080/check \
  -H 'Content-Type: application/json' \
  -d '{"log":{"level":"debug"}}'
```

Пример ответа:

```json
[
  {
    "severity": "LOW",
    "rule": "debug-log",
    "path": "log.level",
    "message": "логирование в debug-режиме",
    "recommendation": "Поменяйте режим на более избирательный (info+)."
  }
]
```

Если проблем нет, то возвращает []

Коды ответа:


`200` - Успех 
`400` - Пустое тело или ошибка разбора yaml/json
`405` - Метод не `POST` для `/check` или не `GET` для `/health`
`413` - Тело запроса больше 10 МиБ

Сервер корректно завершается по `SIGINT`/`SIGTERM` (graceful shutdown, таймаут 10 секунд). Установлены таймауты `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `IdleTimeout`.

Проверка прав файла через `os.Stat` в этом режиме не выполняется, флаг `--silent` игнорируется.

### gRPC-сервер

Запускается так:
```bash
configcheck --grpc :9090
```

Контракт описан в `proto/configcheck/v1/configcheck.proto`:


Проверка через `grpcurl`:

```bash
grpcurl -plaintext \
  -d '{"content":"eyJsb2ciOnsibGV2ZWwiOiJkZWJ1ZyJ9fQ=="}' \
  localhost:9090 configcheck.v1.ConfigCheck/Check
```

`content` - base64-кодированное содержимое конфигурации `{"log":{"level":"debug"}}`.

Коды ошибок gRPC:

`InvalidArgument` - пустое содержимое или ошибка разбора yaml/json.

Сервер корректно завершается по `SIGINT`/`SIGTERM` через `GracefulStop`. Проверка прав файла не выполняется.

## Флаги

`-s`, `--silent` - Не завершаться с кодом `1` при найденных проблемах, для серверных режимов игнорируется
`--stdin` - Читать конфигурацию из stdin
`--dir <path>` - Рекурсивный анализ каталога
`--http <addr>` - Запустить HTTP-сервер с REST API
`--grpc <addr>` - Запустить gRPC-сервер
`-h`, `--help` - Показать справку

Формы записи: `--http :8080` и `--http=:8080` эквивалентны. Для `--dir`, `--http`, `--grpc` значение обязательно.

## Коды возврата

Для CLI-режимов коды ошибок (файл, `--stdin`, `--dir`):

`0` - Проблем нет, либо указан `--silent`, либо сервер завершился штатно
`1` - Найдены проблемы
`2` - Ошибка аргументов, чтения, разбора или запуска сервера

Для режимов `--http`, `--grpc` код `1` не используется: штатное завершение - `0`, ошибка запуска - `2`.

## Что проверяется

Правила содержимого (применяются во всех режимах):


- `debug-log` - уровень (severity) `LOW`. `level: debug`, а также ключи, содержащие `debug`, со значением `true`
- `plaintext-password` - `HIGH`. Ключи `password`, `passwd`, `pwd`, `secret` с непустым строковым значением, не похожим на ссылку на секрет (`${...}`, `env:...`, `{{...}}`) 
- `open-bind` - `MEDIUM`. Ключи `host`, `bind`, `listen`, `addr`, `endpoint` со значением `0.0.0.0`, `::`, `[::]` или содержащим их 
- `tls-disabled` - `HIGH`. `tls`/`ssl`/`tls_enabled`/`ssl_enabled: false`; `InsecureSkipVerify: true`; `verify: false` 
- `broad-permissions` - `HIGH`. Ключи `permission`, `mode`, `chmod`, `rights`, `access` со значениями `777`, `666`, `0777`, `0666`, `rwxrwxrwx` 
- `weak-algorithm` - `HIGH`. Ключи `algorithm`, `algo`, `digest`, `cipher`, `hash`, `kdf`, `signature`, `protocol` со значениями `MD5`, `SHA1`, `DES`, `3DES`, `RC4`, `Blowfish`, `SSLv3`, `TLS 1.0/1.1`, `none`, `null` 

Правила файла (применяются только при чтении из файла и в `--dir`):

- `config-file-permissions` - `HIGH`. Файл доступен на запись всем (`perm & 0002 != 0`), либо на файле стоят специальные биты (`setuid`/`setgid`/`sticky`) 
- `config-file-permissions` - `MEDIUM`. Файл доступен на запись группе (`perm & 0020 != 0`), либо на чтение всем (`perm & 0004 != 0`)

Пути к полям формируются в нотации через точку: `log.level`, `servers[0].password`. Для файловых правил путь - это путь к самому файлу.

## Формат вывода

Для CLI, `--stdin`, `--dir`:

```text
[LOW] log.level: логирование в debug-режиме
  Рекомендация: Поменяйте режим на более избирательный (info+).
[HIGH] storage.digest-algorithm: слишком слабый алгоритм - MD5
  Рекомендация: Замените его на более безопасный: SHA-256+, AES-GCM, TLS 1.2+.
```

В `--dir` перед выводом проблем каждого файла печатается заголовок `=== <path> ===`, а в конце - сводка.

Пример вывода:

```text
=== cmd/config-check/samples/clean.yaml ===
[MEDIUM] cmd/config-check/samples/clean.yaml:cmd/config-check/samples/clean.yaml: файл конфигурации доступен на запись группе (mode 0664)
  Рекомендация: ограничьте права: chmod 640 "cmd/config-check/samples/clean.yaml"
Ошибка cmd/config-check/samples/invalid.yaml: parse yaml: yaml: line 1: did not find expected ',' or ']'

=== cmd/config-check/samples/problems.json ===
[MEDIUM] cmd/config-check/samples/problems.json:cmd/config-check/samples/problems.json: файл конфигурации доступен на запись группе (mode 0664)
  Рекомендация: ограничьте права: chmod 640 "cmd/config-check/samples/problems.json"
[LOW] cmd/config-check/samples/problems.json:log.level: логирование в debug режиме
  Рекомендация: поменяйте режим на более избирательный (info+)
[HIGH] cmd/config-check/samples/problems.json:tls: TLS/SSL отключен
  Рекомендация: включите TLS/SSL и используйте актуальные версии протокола

=== cmd/config-check/samples/problems.yaml ===
[MEDIUM] cmd/config-check/samples/problems.yaml:cmd/config-check/samples/problems.yaml: файл конфигурации доступен на запись группе (mode 0664)
  Рекомендация: ограничьте права: chmod 640 "cmd/config-check/samples/problems.yaml"
[LOW] cmd/config-check/samples/problems.yaml:log.level: логирование в debug режиме
  Рекомендация: поменяйте режим на более избирательный (info+)
[MEDIUM] cmd/config-check/samples/problems.yaml:server.host: адрес 0.0.0.0/:: не ограничивает интерфейс прослушивания
  Рекомендация: Укажите конкретный интерфейс или ограничьте доступ сетевыми политиками
[HIGH] cmd/config-check/samples/problems.yaml:server.tls.enabled: TLS/SSL отключен
  Рекомендация: включите TLS/SSL и используйте актуальные версии протокола

Проверено файлов: 3, найдено проблем: 8, ошибок: 1
exit status 2
```

Для HTTP и gRPC выводится json:

```json
[
  {
    "severity": "LOW",
    "rule": "debug-log",
    "path": "log.level",
    "message": "логирование в debug-режиме",
    "recommendation": "Поменяйте режим на более избирательный (info+)."
  }
]
```

Поле `file` (`omitempty`) заполняется только в режиме `--dir` и в JSON-выводе HTTP API не появляется.

## Генерация protobuf

Перед сборкой и тестами нужно сгенерировать Go-код из `.proto`:

```bash
go install github.com/bufbuild/buf/cmd/buf@latest
buf generate
```

Или через `make`:

```bash
make generate
make test
```

Сгенерированные файлы лежат в `api/gen/configcheck/v1/` (каталог добавлен в `.gitignore`). CI и `Makefile` пересоздают их перед сборкой.

## Тесты и CI

```bash
go vet ./...
go test ./...
```

Покрыты:

- разбор YAML и JSON, определение формата;
- каждое правило на примерах из задания и на безопасных конфигурациях;
- файловые правила;
- рекурсивный обход каталога, включая ошибки разбора и заполнение поля `file`;
- HTTP API: успех, пустое тело, невалидное тело, неверный метод, `/health`;
- gRPC API: успех, пустое содержимое, невалидное содержимое, безопасная конфигурация.

CI настроен в `.github/workflows/ci.yml`: установка Go, установка `buf`, генерация protobuf, `go vet`, `go test`.

## Ограничения

- Поддерживаются только YAML и JSON. TOML, INI, HCL и прочие не поддерживаются. Файлы с расширениями, отличными от `.yaml`, `.yml`, `.json`, в режиме `--dir` пропускаются.
- Формат определяется по расширению (в CLI) или по содержимому (в `--stdin` и HTTP/gRPC). Если расширение не совпадает с содержимым, поведение такое: `.json` с YAML внутри не разберётся (JSON-парсер упадёт, YAML-парсер как fallback в CLI-режиме не используется - возвращается ошибка разбора). В `--stdin` и API fallback между парсерами есть.
- Целевая платформа Linux
- Правило `broad-permissions` смотрит на значения полей конфигурации (например `mode: "0777"`), а не на реальные права файлов, на которые конфиг ссылается.
- Правило `plaintext-password` - эвристика по имени ключа и виду значения. Оно не отличает настоящий пароль от, например, имени пользователя в поле `password_file`, и может давать ложные срабатывания на нестандартных именах ключей. Значения, начинающиеся с `$`, `env:`, `{{`, считаются ссылками на секрет и не считаются проблемой.
- Список слабых алгоритмов фиксированный. Незнакомые значения не проверяются.
- Для grpc и http нет аутентификации и TLS - предполагается запуск в доверенном окружении или за обратным прокси. Тело запроса ограничено 10 МиБ.
- В Рекурсивном обходе cимлинки не разыменовываются. Циклы через симлинки, соответственно, не приводят к зацикливанию, но и файлы по симлинкам не анализируются.
- `--silent` подавляет только код возврата `1`, вывод проблем не подавляет.
- Максимальная глубина вложенности не ограничена; обход рекурсивный, на патологически глубоких конфигурациях возможно переполнение стека (на практике маловероятно).
