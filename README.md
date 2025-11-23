# PR Reviewer Assignment Service

Микросервис для автоматического назначения ревьюеров на Pull Request'ы.

## Описание

Сервис позволяет:
- Управлять командами и участниками
- Автоматически назначать ревьюеров на PR из команды автора
- Выполнять переназначение ревьюверов
- Получать список PR'ов, назначенных конкретному пользователю
- Управлять активностью пользователей

## Технологии

- **Язык**: Go 1.21
- **HTTP сервер**: net/http (стандартная библиотека)
- **База данных**: PostgreSQL 15
- **Контейнеризация**: Docker, Docker Compose

## Быстрый старт

### Требования

- Docker
- Docker Compose

### Запуск

```bash
docker-compose up
```

Сервис будет доступен на порту `8080`.

Миграции базы данных применяются автоматически при первом запуске PostgreSQL контейнера.

## API Endpoints

### Teams

#### POST /team/add
Создать команду с участниками (создаёт/обновляет пользователей)

**Request:**
```json
{
  "team_name": "backend",
  "members": [
    {
      "user_id": "u1",
      "username": "Alice",
      "is_active": true
    },
    {
      "user_id": "u2",
      "username": "Bob",
      "is_active": true
    }
  ]
}
```

#### GET /team/get?team_name=backend
Получить команду с участниками

### Users

#### POST /users/setIsActive
Установить флаг активности пользователя

**Request:**
```json
{
  "user_id": "u2",
  "is_active": false
}
```

#### GET /users/getReview?user_id=u2
Получить PR'ы, где пользователь назначен ревьювером

### Pull Requests

#### POST /pullRequest/create
Создать PR и автоматически назначить до 2 ревьюверов из команды автора

**Request:**
```json
{
  "pull_request_id": "pr-1001",
  "pull_request_name": "Add search",
  "author_id": "u1"
}
```

#### POST /pullRequest/merge
Пометить PR как MERGED (идемпотентная операция)

**Request:**
```json
{
  "pull_request_id": "pr-1001"
}
```

#### POST /pullRequest/reassign
Переназначить конкретного ревьювера на другого из его команды

**Request:**
```json
{
  "pull_request_id": "pr-1001",
  "old_user_id": "u2"
}
```

### Health Check

#### GET /health
Проверка работоспособности сервиса

## Структура проекта

```
.
├── main.go                 # Точка входа приложения
├── models/                 # Модели данных
│   └── models.go
├── repository/             # Слой работы с БД
│   └── repository.go
├── handlers/               # HTTP обработчики
│   └── handlers.go
├── migrations/             # SQL миграции
│   └── 001_init.sql
├── Dockerfile              # Docker образ приложения
├── docker-compose.yml      # Конфигурация Docker Compose
├── go.mod                  # Go модули
└── README.md              # Документация
```

## Переменные окружения

- `DB_HOST` - хост базы данных (по умолчанию: `localhost`)
- `DB_PORT` - порт базы данных (по умолчанию: `5432`)
- `DB_USER` - пользователь БД (по умолчанию: `postgres`)
- `DB_PASSWORD` - пароль БД (по умолчанию: `postgres`)
- `DB_NAME` - имя БД (по умолчанию: `pr_reviewer_db`)
- `DB_SSLMODE` - режим SSL (по умолчанию: `disable`)
- `PORT` - порт HTTP сервера (по умолчанию: `8080`)

## Логика работы

### Назначение ревьюверов

При создании PR автоматически назначаются до 2 активных ревьюверов из команды автора, исключая самого автора. Если доступных кандидатов меньше двух, назначается доступное количество (0/1).

### Переназначение

Переназначение заменяет одного ревьювера на случайного активного участника из команды заменяемого ревьювера. После MERGED менять список ревьюверов нельзя.

### Идемпотентность merge

Операция merge является идемпотентной - повторный вызов не приводит к ошибке и возвращает актуальное состояние PR.

## Принятые решения

1. **Использование стандартной библиотеки**: Выбран `net/http` вместо сторонних фреймворков для простоты и соответствия требованиям.

2. **Структура проекта**: Простая структура с разделением на модели, репозиторий и handlers для лучшей организации кода.

3. **Миграции**: Используется стандартный механизм PostgreSQL для автоматического применения миграций через `docker-entrypoint-initdb.d`.

4. **Обработка ошибок**: Все ошибки обрабатываются согласно OpenAPI спецификации с соответствующими HTTP статусами.

5. **Случайный выбор ревьюверов**: Используется `math/rand` для случайного выбора ревьюверов из доступных кандидатов.

## Сборка и запуск без Docker

### Требования

- Go 1.21 или выше
- PostgreSQL 15

### Установка зависимостей

```bash
go mod download
```

### Применение миграций

```bash
psql -U postgres -d pr_reviewer_db -f migrations/001_init.sql
```

### Запуск

```bash
go run main.go
```

## Тестирование

Примеры запросов с использованием curl:

```bash
# Создать команду
curl -X POST http://localhost:8080/team/add \
  -H "Content-Type: application/json" \
  -d '{"team_name":"backend","members":[{"user_id":"u1","username":"Alice","is_active":true},{"user_id":"u2","username":"Bob","is_active":true}]}'

# Создать PR
curl -X POST http://localhost:8080/pullRequest/create \
  -H "Content-Type: application/json" \
  -d '{"pull_request_id":"pr-1001","pull_request_name":"Add search","author_id":"u1"}'

# Получить PR'ы пользователя
curl "http://localhost:8080/users/getReview?user_id=u2"
```

## Лицензия

Этот проект создан в рамках тестового задания.

