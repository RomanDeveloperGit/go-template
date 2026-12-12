# go-template

Каркас Go-сервиса: HTTP-сервер, отдельный сервер метрик Prometheus, пробы для
Kubernetes, структурный лог и graceful shutdown. Доменной логики нет — функциональность
наращивается на готовые слои.

Репозиторий используется как шаблон: при форке под реальный проект меняются
название, описание, стек и структура из разделов ниже.

## Содержание

- [Возможности](#возможности)
- [Стек](#стек)
- [Структура](#структура)
- [Требования](#требования)
- [Быстрый старт](#быстрый-старт)
- [Команды](#команды)
- [Разработка](#разработка)
- [CI/CD](#cicd)
- [Планы](#планы)

## Возможности

- HTTP API на `net/http` без фреймворка
- Отдельный сервер метрик Prometheus на своём порту
- Пробы liveness и readiness для Kubernetes
- Опциональный клиент PostgreSQL на `pgxpool` с пулом соединений, `Ping` и graceful shutdown
- Опциональный клиент Redis на `go-redis` с пулом соединений, `Ping` и graceful shutdown
- Опциональный клиент MongoDB на `mongo-driver` с пулом соединений, `Ping` и graceful shutdown
- Опциональный клиент ClickHouse на `clickhouse-go` с пулом соединений, `Ping` и graceful shutdown
- Опциональный продюсер Kafka на `franz-go` с буфером, `Produce`, `Ping` и graceful shutdown
- Консьюмер Kafka на `franz-go`: consumer group, ручной коммит offset после обработки, graceful shutdown
- Middleware: recovery, trace-id, access-log, метрики запросов
- Конфигурация из переменных окружения с валидацией
- Структурное логирование через `log/slog`
- Управление жизненным циклом компонентов и graceful shutdown
- Docker-образ: multi-stage, статический бинарь, запуск от non-root

## Стек

| Что | Версия / инструмент |
| --- | --- |
| Go | 1.27.2 |
| HTTP | `net/http` (stdlib) |
| PostgreSQL | `github.com/jackc/pgx/v5` (`pgxpool`) |
| Redis | `github.com/redis/go-redis/v9` |
| MongoDB | `go.mongodb.org/mongo-driver/v2` |
| ClickHouse | `github.com/ClickHouse/clickhouse-go/v2` |
| Kafka | `github.com/twmb/franz-go` |
| Конфиг | `github.com/caarlos0/env/v11` |
| Метрики | `github.com/prometheus/client_golang` |
| Lifecycle | `github.com/RomanDeveloperGit/go-lifecycle` |
| Логи | `log/slog` |
| Таск-раннер | [Task](https://taskfile.dev) 3.x |
| Линтер | `golangci-lint` v2.15.0 |
| Форматтеры | `gofumpt`, `gci`, `golines` |
| Хот-релоад | `air` |
| Git-хуки | `lefthook` |
| Контейнеры | Docker (multi-stage) |
| CI/CD | GitHub Actions |

## Структура

```
cmd/app/       точка входа
internal/
  app/          сборка приложения: компоненты, старт, graceful shutdown
  config/       конфигурация из env
  logger/       настройка slog
  metrics/      коллектор Prometheus
  infra/
    postgres/   клиент PostgreSQL на pgxpool
    redis/      клиент Redis на go-redis
    mongo/      клиент MongoDB на mongo-driver
    clickhouse/ клиент ClickHouse на clickhouse-go
    kafka/      общие настройки подключения к Kafka
      producer/ продюсер Kafka на franz-go
      consumer/ консьюмер Kafka
  models/       доменные модели и типы приложения
  repository/   доступ к данным: запросы к БД и маппинг в типы приложения
  service/      бизнес-логика и сценарии
  errs/         прикладные ошибки
  transport/
    httpserver/ HTTP-сервер
    metrics/    сервер метрик Prometheus
    kafka/      маршрутизация Kafka-сообщений по топикам
docs/adr/      архитектурные решения
skills/        скиллы и правила для ИИ-агентов
AGENTS.md      точка входа для агентов: навигация по правилам проекта
opencode.jsonc конфиг OpenCode
Taskfile.yml   локальные команды
```
## Требования

- Go 1.27+ — версия зафиксирована в `go.mod`
- [Task](https://taskfile.dev/installation/) 3.x
- Git
- Docker — только для запуска в контейнере

Установка Task на macOS:

```bash
brew install go-task
```

## Быстрый старт

1. Клонировать репозиторий и перейти в него:

   ```bash
   git clone <repo-url> go-template
   cd go-template
   ```

2. Установить модули, dev-инструменты и git-хуки:

   ```bash
   task bootstrap
   ```

3. Запустить с хот-релоадом:

   ```bash
   task start:hot
   ```

   Переменные окружения для локального запуска заданы в `Taskfile.yml`, отдельный
   `.env` не нужен. Полный список с описанием — в `.env.example`.

4. Проверить, что сервис отвечает
## Команды

Все команды живут в `Taskfile.yml`.

### Зависимости

| Команда | Что делает |
| --- | --- |
| `task bootstrap` | Скачать модули, установить инструменты и git-хуки |
| `task mod:download` | Скачать зависимости из `go.mod`/`go.sum` |
| `task mod:tidy` | Синхронизировать `go.mod`/`go.sum`; `-- -w` — исправить |

### Качество кода

| Команда | Что делает |
| --- | --- |
| `task lint` | Запустить `golangci-lint` |
| `task format` | Отформатировать код: `gofumpt`, `gci`, `golines` |

### Тесты

| Команда | Что делает |
| --- | --- |
| `task test` | Тесты |
| `task test:race` | Тесты с race detector |
| `task cover` | Покрытие в `tmp/coverage/coverage.out` |
| `task cover:html` | HTML-отчёт покрытия |

### Сборка и запуск

| Команда | Что делает |
| --- | --- |
| `task build` | Собрать бинарь в `bin/app` |
| `task start:hot` | Запуск с хот-релоадом |
| `task start:int` | Собрать и запустить как в int |
| `task start:int:with-docker` | Собрать и запустить в Docker |

## Разработка

- Стиль кода, структура слоёв, работа с ошибками, контекстом, ресурсами,
  наблюдаемостью и правила проверок — открывай `AGENTS.md`: это единственная
  точка входа, оттуда навигация по правилам. Новый код повторяет ближайший
  аналог, а не вводит новый паттерн.
- Архитектурные решения — в `docs/adr`. Существенное решение оформляется новым ADR.
- Коммиты — по [Conventional Commits](https://www.conventionalcommits.org/):
  `feat(scope): ...`, `fix(scope): ...`. Формат проверяет хук `commit-msg`.

## CI/CD

Два workflow работают последовательно: сначала CI проверяет изменения, затем
Release публикует результат.

1. **CI** (`ci.yml`) — на каждый push и PR:
   1. линт `golangci-lint`;
   2. проверка формата;
   3. проверка `go.mod`/`go.sum` через `go mod tidy -diff`;
   4. тесты с race и покрытием;
   5. сборка бинаря;
   6. сборка Docker-образа (без публикации).

2. **Release** (`release.yml`) — после успешного CI на дефолтной ветке:
   1. версия по conventional commits: `feat` → minor, `!` или
      `BREAKING CHANGE` → major, иначе patch;
   2. тег `vX.Y.Z` и `CHANGELOG.md`;
   3. GitHub Release с бинарём;
   4. публикация образа в GHCR.

### Что настроить в репозитории

- Включить Actions — по умолчанию включены.
- Дать workflow-правам `Read and write`: Settings → Actions → General →
  Workflow permissions.
- Отдельные секреты не нужны: используется встроенный `GITHUB_TOKEN`, право
  `packages: write` уже выдано в workflow.

## Планы

См. `TODO.md`.
