.PHONY: build up down restart logs clean test

# Сборка проекта
build:
	docker-compose build

# Запуск сервисов
up:
	docker-compose up -d

# Остановка сервисов
down:
	docker-compose down

# Перезапуск сервисов
restart: down up

# Просмотр логов
logs:
	docker-compose logs -f

# Очистка (останавливает и удаляет контейнеры, volumes)
clean:
	docker-compose down -v
	docker system prune -f

# Запуск в интерактивном режиме
run:
	docker-compose up

# Сборка и запуск
build-up: build up

# Просмотр логов только приложения
logs-app:
	docker-compose logs -f app

# Просмотр логов только БД
logs-db:
	docker-compose logs -f postgres

