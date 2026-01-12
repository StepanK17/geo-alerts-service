# Geo Alerts Service

Backend-сервис на Go для ядра системы геооповещений. Мобильное приложение отправляет координаты, сервис синхронно возвращает ближайшие опасные зоны и асинхронно отправляет вебхук в новостной портал.

## Технологии

- Go 1.25.4
- Gin
- PostgreSQL 15
- Redis (очередь + кэш)
- Docker / docker-compose

## Быстрый старт (Docker)

```bash
docker compose up --build
```

Сервисы:
- API: `http://localhost:8080`
- Webhook mock: `http://localhost:9090`
- Postgres: `localhost:5432`
- Redis: `localhost:6379`

## Локальный запуск без Docker

1) Поднять Postgres и Redis локально.
2) Применить миграции:

```bash
go run ./cmd/migrator -path ./migrations -database "postgres://postgres:secret@localhost:5432/geo_alerts?sslmode=disable" up
```

3) Запустить API:

```bash
export API_KEY=your-api-key
export WEBHOOK_URL=http://localhost:9090/webhook
go run ./cmd/api
```

4) Запустить webhook mock:

```bash
go run ./cmd/webhook-mock
```

## Конфигурация (ENV)

Полный список переменных см. в `.env.example`.

Ключевые:
- `API_KEY` обязательный, используется для защищенных эндпоинтов.
- `WEBHOOK_URL` обязательный, URL для отправки вебхуков.
- `STATS_TIME_WINDOW_MINUTES` окно для статистики.

## Миграции

```bash
go run ./cmd/migrator -path ./migrations -database "<dsn>" up
go run ./cmd/migrator -path ./migrations -database "<dsn>" down
```

## Makefile

Основные команды:

```bash
make docker-up
make docker-down
make run
make run-mock
make test
make test-unit
make migrate-up DB_DSN="postgres://postgres:secret@localhost:5432/geo_alerts?sslmode=disable"
make migrate-down DB_DSN="postgres://postgres:secret@localhost:5432/geo_alerts?sslmode=disable"
```

Примечание:
- Если используете Docker, достаточно `make docker-up` — миграции применяются автоматически.
- Если запускаете локально без Docker, используйте `make migrate-up` и `make run`.

## Ngrok (для вебхуков)

Ngrok пробрасывает публичный HTTPS-адрес на локальный сервис.

1) Запустить webhook mock на 9090.
2) Запустить ngrok:

```bash
ngrok http 9090
```

3) Взять публичный URL вида `https://xxxxx.ngrok-free.app` и выставить:

```bash
export WEBHOOK_URL=https://xxxxx.ngrok-free.app/webhook
```

## API

Все ответы JSON. Для защищенных эндпоинтов используйте заголовок:

```
Authorization: Bearer <API_KEY>
```

### Health

```bash
curl http://localhost:8080/api/v1/system/health
```

### Создать инцидент

```bash
curl -X POST http://localhost:8080/api/v1/incidents \
  -H "Authorization: Bearer test-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Пожар",
    "description": "Сильное задымление",
    "latitude": 55.751244,
    "longitude": 37.618423,
    "radius": 500
  }'
```

### Список инцидентов

```bash
curl "http://localhost:8080/api/v1/incidents?limit=20&offset=0&status=active" \
  -H "Authorization: Bearer test-api-key"
```

### Получить инцидент

```bash
curl http://localhost:8080/api/v1/incidents/1 \
  -H "Authorization: Bearer test-api-key"
```

### Обновить инцидент

```bash
curl -X PUT http://localhost:8080/api/v1/incidents/1 \
  -H "Authorization: Bearer test-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Пожар (обновлено)",
    "radius": 700
  }'
```

### Деактивировать инцидент

```bash
curl -X DELETE http://localhost:8080/api/v1/incidents/1 \
  -H "Authorization: Bearer test-api-key"
```

### Проверка координат (публичный)

```bash
curl -X POST http://localhost:8080/api/v1/location/check \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user-1",
    "latitude": 55.751244,
    "longitude": 37.618423
  }'
```

### Статистика по зонам

```bash
curl http://localhost:8080/api/v1/incidents/stats
```

## Примечания

- Отправка вебхуков асинхронная, с retry и экспоненциальной задержкой.
- Активные инциденты кэшируются в Redis.
