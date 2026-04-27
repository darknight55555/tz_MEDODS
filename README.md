# Task Service

Сервис для управления задачами с HTTP API на Go.

## Периодические задачи

Сервис поддерживает периодичность задач. Периодическая задача хранится как **шаблон**, а реальные задачи на конкретные дни создаются как **экземпляры** (occurrences) с `template_id` и `scheduled_for`.

При `GET /api/v1/tasks` сервис автоматически “донаращивает” экземпляры на запрошенный диапазон дат (по умолчанию **сегодня…сегодня+30 дней, UTC**) и возвращает только реальные задачи (одноразовые + экземпляры). Шаблоны в список не попадают.

## Требования

- Go `1.23+`
- Docker и Docker Compose

## Быстрый запуск через Docker Compose

```bash
docker compose up --build
```

После запуска сервис будет доступен по адресу `http://localhost:8080`.

Если `postgres` уже запускался ранее со старой схемой, пересоздай volume:

```bash
docker compose down -v
docker compose up --build
```

Причина в том, что SQL-файлы из `migrations/*.sql` монтируются в `docker-entrypoint-initdb.d` и применяются только при инициализации пустого data volume.

## Swagger

Swagger UI:

```text
http://localhost:8080/swagger/
```

OpenAPI JSON:

```text
http://localhost:8080/swagger/openapi.json
```

## API

Базовый префикс API:

```text
/api/v1
```

Основные маршруты:

- `POST /api/v1/tasks`
- `GET /api/v1/tasks?from=YYYY-MM-DD&to=YYYY-MM-DD`
- `GET /api/v1/tasks/{id}`
- `PUT /api/v1/tasks/{id}`
- `DELETE /api/v1/tasks/{id}`

### Примеры

Создать одноразовую задачу на дату:

```bash
curl -s -X POST http://localhost:8080/api/v1/tasks \
  -H 'Content-Type: application/json' \
  -d '{
    "title":"Обход пациентов",
    "description":"Терапевтическое отделение",
    "status":"new",
    "scheduled_for":"2026-04-27"
  }'
```

Создать периодическую задачу “каждые 2 дня”:

```bash
curl -s -X POST http://localhost:8080/api/v1/tasks \
  -H 'Content-Type: application/json' \
  -d '{
    "title":"Ежедневный обзвон пациентов",
    "description":"С 9:00 до 11:00",
    "recurrence":{"type":"daily","every_n_days":2,"start_date":"2026-04-27"}
  }'
```

Получить список задач на диапазон (с генерацией экземпляров):

```bash
curl -s "http://localhost:8080/api/v1/tasks?from=2026-04-27&to=2026-05-10"
```
