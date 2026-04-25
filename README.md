# Subscriptions API

REST-сервис для агрегации онлайн-подписок пользователей.

## Стек

- Go 1.23, `chi/v5`, `pgx/v5`, `log/slog`
- PostgreSQL 16, миграции через `golang-migrate`
- Конфиг через `.env` / переменные окружения (`envconfig`)
- Swagger (`swaggo/swag`)
- Docker / docker compose

## Структура

```
cmd/api
internal/
  config
  domain
  service
  repository/postgres
  handler
  server
  logger
migrations
docs
```

## Запуск

```bash
cp .env.example .env
docker compose up --build
```

Поднимаются `postgres` (с healthcheck), `migrate` (накатывает миграции и завершает работу) и `api` на `:8080`.

Проверить:

- `http://localhost:8080/health`
- `http://localhost:8080/swagger/index.html`
- `http://localhost:8080/api/v1/subscriptions`

## Локальная разработка

```bash
make tidy
make swag    # перегенерация docs/
make test
make build   # ./bin/api
```

## Эндпоинты

| Метод  | Путь                                | Описание                                  |
|--------|-------------------------------------|-------------------------------------------|
| POST   | `/api/v1/subscriptions`             | создать подписку                          |
| GET    | `/api/v1/subscriptions/{id}`        | получить подписку по ID                   |
| PUT    | `/api/v1/subscriptions/{id}`        | обновить подписку                         |
| DELETE | `/api/v1/subscriptions/{id}`        | удалить подписку                          |
| GET    | `/api/v1/subscriptions`             | список (`user_id`, `service_name`, `limit`, `offset`) |
| GET    | `/api/v1/subscriptions/total`       | сумма стоимости подписок за период        |
| GET    | `/health`                           | healthcheck                               |
| GET    | `/swagger/index.html`               | Swagger UI                                |

### Примеры

```bash
curl -X POST http://localhost:8080/api/v1/subscriptions \
  -H 'Content-Type: application/json' \
  -d '{
        "service_name": "Yandex Plus",
        "price": 400,
        "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
        "start_date": "07-2025"
      }'
```

```bash
curl 'http://localhost:8080/api/v1/subscriptions?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&limit=20'
```

```bash
curl 'http://localhost:8080/api/v1/subscriptions/total?from=01-2025&to=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba'
```

## Даты

`start_date`, `end_date`, `from`, `to` — строка `MM-YYYY`. В БД лежит как `DATE`,
выровненный на 1 число месяца (CHECK-constraint).

## Total

`GET /subscriptions/total` суммирует `price * число_месяцев_пересечения` подписки
с запрошенным `[from, to]`. Если `end_date` не задан — подписка считается активной
до `to`.

## Тесты

```bash
make test
make cover   # coverage.html
```
