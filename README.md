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



## Переменные окружения

- `DB_HOST` - хост базы данных (по умолчанию: `localhost`)
- `DB_PORT` - порт базы данных (по умолчанию: `5432`)
- `DB_USER` - пользователь БД (по умолчанию: `postgres`)
- `DB_PASSWORD` - пароль БД (по умолчанию: `postgres`)
- `DB_NAME` - имя БД (по умолчанию: `pr_reviewer_db`)
- `DB_SSLMODE` - режим SSL (по умолчанию: `disable`)
- `PORT` - порт HTTP сервера (по умолчанию: `8080`)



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



