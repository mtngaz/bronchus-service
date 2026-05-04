# bronchus-service

HTTP-сервис для управления бронированиями мест с хранением данных в PostgreSQL.

## Возможности

- `GET /ping` — проверка доступности сервиса
- `POST /book` — создание бронирования
- `GET /booklist` — получение списка бронирований по пользователю или месту
- graceful shutdown по `SIGINT` / `SIGTERM`

## Требования

- Go 1.25+
- Docker и Docker Compose — если хотите поднимать PostgreSQL в контейнере

## Переменные окружения

Сервис использует следующие переменные окружения для подключения к PostgreSQL:

- `DB_HOST` — хост БД, по умолчанию `localhost`
- `DB_PORT` — порт БД, по умолчанию `5432`
- `DB_USER` — пользователь БД, по умолчанию `postgres`
- `DB_PASSWORD` — пароль БД, по умолчанию `postgres`
- `DB_NAME` — имя БД, по умолчанию `contest`

Пример значений находится в файле `.env.example`.

## Запуск PostgreSQL через Docker

1. Скопируйте пример env-файла:

```bash
cp .env.example .env
```

2. Поднимите PostgreSQL:

```bash
docker compose up -d
```

При первом запуске контейнера автоматически создается таблица `bookings` из файла `docker/postgres/init/001_create_bookings.sql`.

### Если порт 5432 уже занят

Можно запустить PostgreSQL на другом порту:

```bash
DB_PORT=55432 docker compose up -d
```

Тогда сервис тоже нужно запускать с тем же значением `DB_PORT`.

## Схема таблицы

```sql
CREATE TABLE bookings (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL,
    place_id INTEGER NOT NULL,
    time_from TIMESTAMP NOT NULL,
    time_to TIMESTAMP NOT NULL
);
```

## Запуск сервиса

Сервис ожидает аргумент командной строки `--port`:

```bash
go run ./cmd/bronchus-service --port 8080
```

Если БД поднята не на стандартном порту, передайте переменные окружения:

```bash
DB_PORT=55432 go run ./cmd/bronchus-service --port 8080
```

## Сборка

```bash
go build ./...
```

## API

### `GET /ping`

Проверка доступности сервиса.

Пример:

```bash
curl http://127.0.0.1:8080/ping
```

Ответ:

```json
{"status":"ok"}
```

### `POST /book`

Создание нового бронирования.

Query-параметры:

- `place_id` — ID места
- `user_id` — ID пользователя
- `from` — начало бронирования в формате RFC3339
- `to` — конец бронирования в формате RFC3339

Пример:

```bash
curl -X POST 'http://127.0.0.1:8080/book?place_id=5&user_id=10&from=2024-01-01T10:00:00Z&to=2024-01-01T12:00:00Z'
```

Ответы:

- `200 OK` — бронирование создано
- `409 Conflict` — интервал пересекается с существующим бронированием для этого места

Два полуинтервала `[from1, to1)` и `[from2, to2)` считаются пересекающимися, если `from2 < to1` при `from1 < from2`.

### `GET /booklist`

Возвращает список бронирований, отсортированный по `(from, id)` по возрастанию.

Нужно передать ровно один из параметров:

- `user_id`
- `place_id`

Пример по месту:

```bash
curl 'http://127.0.0.1:8080/booklist?place_id=5'
```

Пример ответа:

```json
{
  "bookings": [
    {
      "id": 1,
      "user_id": 10,
      "place_id": 5,
      "from": "2024-01-01T10:00:00Z",
      "to": "2024-01-01T12:00:00Z"
    }
  ]
}
```

## Остановка

Сервис поддерживает graceful shutdown при получении `SIGINT` или `SIGTERM`.

## Проверенный сценарий

Локально были проверены:

- успешная сборка `go build ./...`
- `GET /ping`
- успешное создание бронирования
- возврат `409 Conflict` при пересечении интервалов
- получение списка бронирований через `GET /booklist`
