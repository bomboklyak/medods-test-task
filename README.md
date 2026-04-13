# Task Service

Сервис для управления задачами с HTTP API на Go.

## Что реализовано

Базовый CRUD задач расширен поддержкой периодических задач:

- каждый `n`-й день;
- каждый месяц в конкретное число (от `1` до `30`);
- конкретные даты;
- только четные или только нечетные дни месяца.

Также добавлен отдельный endpoint генерации задач на дату:

- `POST /api/v1/tasks/generate`

Он создает обычные задачи из периодических шаблонов, которые подходят под указанную дату.

## Принятые предположения

- Периодическая задача хранится как шаблон (`is_recurring = true`).
- По шаблону создаются конкретные задачи-экземпляры на даты через endpoint генерации.
- Повторный запуск генерации на ту же дату не создает дубликаты (идемпотентность).
- Сгенерированные задачи создаются со статусом `new`.
- Для режима `every_n_days`:
  - `interval_days` обязателен и > 0;
  - `anchor_date` опционален; если не задан, берется текущая дата (UTC).
- Для `monthly` допустимы только дни `1..30`, как в условии задания.
- Все вычисления периодичности делаются в UTC.

## Требования

- Go `1.23+`
- Docker и Docker Compose

## Быстрый запуск через Docker Compose

```bash
docker compose up --build
```

После запуска сервис доступен по адресу `http://localhost:8080`.

Если `postgres` уже запускался ранее со старой схемой, пересоздайте volume:

```bash
docker compose down -v
docker compose up --build
```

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
- `GET /api/v1/tasks`
- `GET /api/v1/tasks/{id}`
- `PUT /api/v1/tasks/{id}`
- `DELETE /api/v1/tasks/{id}`
- `POST /api/v1/tasks/generate`

## Пример создания периодической задачи (каждый 2-й день)

```json
{
  "title": "Обзвон пациентов",
  "description": "Проверить самочувствие после выписки",
  "status": "new",
  "is_recurring": true,
  "recurrence": {
    "type": "every_n_days",
    "interval_days": 2,
    "anchor_date": "2026-04-01"
  }
}
```

## Пример генерации задач на дату

```json
{
  "date": "2026-04-06"
}
```
