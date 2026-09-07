# URL Shortener

Компактный сервис для сокращения ссылок, написанный на Go.

Сервис позволяет создавать короткие ссылки с автоматически сгенерированным ключом или пользовательским alias, выполнять перенаправление на исходный URL, кэшировать данные в Redis и собирать аналитику переходов.

Основным хранилищем данных является PostgreSQL. Redis используется для ускорения обработки редиректов по паттерну Cache-Aside. Ошибки при записи аналитики не влияют на выполнение перенаправления пользователя.

## Архитектура и стек

Приложение разделено на несколько слоёв:

`HTTP Handler → Service → Repository / Cache → PostgreSQL / Redis`

HTTP-обработчики принимают запросы и передают их сервисному слою. Сервисный слой содержит основную бизнес-логику и взаимодействует с PostgreSQL через repository-слой, а также с Redis через отдельный cache-слой.

PostgreSQL является основным источником данных (source of truth), а Redis используется только для ускорения поиска исходного URL при редиректе.

Используемые технологии:

- Go 1.24
- стандартная библиотека `net/http`
- PostgreSQL 15
- `pgx`
- Redis 7
- `golang-migrate`
- Docker
- Docker Compose
- GitHub Actions

## Структура проекта

```text
cmd/server/          точка входа приложения и graceful shutdown
internal/cache/      работа с Redis и Cache-Aside
internal/config/     конфигурация через переменные окружения
internal/database/   подключение к PostgreSQL
internal/httpapi/    маршрутизация и HTTP-обработчики
internal/model/      модели предметной области
internal/repository/ работа с PostgreSQL и интеграционные тесты
internal/service/    бизнес-логика приложения
internal/shortkey/   криптографическая генерация base62-ключей
migrations/          версионируемые миграции PostgreSQL
```

## Конфигурация

Приложение настраивается через переменные окружения.

| Переменная | Значение по умолчанию | Назначение |
| --- | --- | --- |
| `PORT` | `8000` | HTTP-порт приложения |
| `DATABASE_URL` | локальный PostgreSQL URL | строка подключения к PostgreSQL |
| `DATABASE_CONNECT_TIMEOUT` | `5s` | таймаут подключения к БД |
| `SHUTDOWN_TIMEOUT` | `10s` | таймаут graceful shutdown |
| `REDIS_URL` | `redis://localhost:6379/0` | строка подключения к Redis |
| `REDIRECT_CACHE_TTL` | `20m` | время хранения редиректа в кэше |
| `REDIS_TIMEOUT` | `500ms` | таймаут операций Redis |
| `APP_PORT` | `8000` | порт хоста при запуске через Compose |

Значения времени задаются в формате Go Duration (`5s`, `20m` и т. д.).

Учётные данные, используемые в локальной конфигурации Docker Compose, предназначены только для разработки и не требуют внешних секретов.

## Запуск через Docker Compose

Для сборки и запуска приложения:

```sh
docker compose up --build
```

Docker Compose:

1. запускает PostgreSQL;
2. применяет все миграции;
3. запускает Redis;
4. запускает приложение.

Для использования другого порта:

```sh
APP_PORT=18000 docker compose up --build
```

После запуска приложение будет доступно по адресу:

```text
http://localhost:18000
```

Если `APP_PORT` не указан, используется порт `8000`.

## Миграции

Для управления миграциями доступны команды:

```sh
make migrate-up
make migrate-down
make migrate-version
```

По умолчанию миграции используют адрес PostgreSQL внутри сети Docker Compose.

При необходимости URL подключения можно переопределить через:

```text
MIGRATE_DATABASE_URL
```

При использовании standalone-версии Compose:

```sh
COMPOSE=docker-compose make migrate-up
```

В базе данных используются две основные таблицы:

- `urls` — информация о сокращённых ссылках;
- `clicks` — информация о переходах.

Записи `clicks` связаны с `urls` через внешний ключ с `ON DELETE CASCADE`.

## API

| Метод | Endpoint | Описание |
| --- | --- | --- |
| `GET` | `/health` | проверка работоспособности процесса |
| `GET` | `/ready` | проверка готовности PostgreSQL |
| `POST` | `/api/v1/urls` | создание короткой ссылки |
| `GET` | `/api/v1/urls/{id}` | получение ссылки по ID |
| `GET` | `/r/{short_key}` | регистрация перехода и `302 Redirect` |
| `GET` | `/api/v1/stats/{short_key}` | получение статистики переходов |

### Создание короткой ссылки

Пример запроса:

```sh
curl -X POST http://localhost:8000/api/v1/urls \
  -H 'Content-Type: application/json' \
  -d '{"original_url":"https://example.com","custom_alias":"example1"}'
```

Пример ответа:

```json
{
  "id": 1,
  "original_url": "https://example.com",
  "short_key": "example1",
  "created_at": "2026-09-06T06:48:49Z",
  "expires_at": null
}
```

Если `custom_alias` не указан, сервис автоматически генерирует криптографически случайный base62-ключ.

### Редирект

Для перехода по короткой ссылке:

```sh
curl -i http://localhost:8000/r/example1
```

Сервис возвращает:

```text
HTTP/1.1 302 Found
Location: https://example.com
```

При обработке редиректа сервис сначала пытается получить исходный URL из Redis.

```text
GET /r/{short_key}
        │
        ▼
      Redis
      /   \
   HIT     MISS / ERROR
    │          │
    │          ▼
    │      PostgreSQL
    │          │
    │      запись в Redis
    │          │
    └────┬─────┘
         ▼
    302 Redirect
```

Если значение найдено в кэше, PostgreSQL для получения URL не используется.

При cache miss или ошибке Redis сервис обращается к PostgreSQL. После успешного получения URL кэш восстанавливается в режиме best-effort.

Таким образом, недоступность Redis не приводит к недоступности редиректов.

## Аналитика переходов

При успешном переходе сервис сохраняет информацию о клике:

- IP-адрес;
- `User-Agent`;
- `Referer`;
- время перехода.

Для определения IP сначала используется первый адрес из `X-Forwarded-For`. Если заголовок отсутствует, используется `RemoteAddr`.

Получить статистику можно через:

```sh
curl http://localhost:8000/api/v1/stats/example1
```

Пример ответа:

```json
{
  "short_key": "example1",
  "total_clicks": 3,
  "unique_visitors": 1,
  "last_click_at": "2026-09-06T06:50:08Z"
}
```

Где:

- `total_clicks` — общее количество переходов;
- `unique_visitors` — количество уникальных непустых IP-адресов;
- `last_click_at` — время последнего перехода.

Ошибка при сохранении аналитики не препятствует редиректу пользователя.

## Тестирование

Для запуска основных проверок:

```sh
make check
```

Интеграционные тесты repository-слоя запускаются при наличии переменной окружения:

```text
TEST_DATABASE_URL
```

Также проверки можно запустить отдельно:

```sh
go test ./...
go vet ./...
go build ./...
```

## CI

В проекте настроен CI через GitHub Actions.

При каждом `push` и `pull request` автоматически выполняются:

- тесты (`go test ./...`);
- статический анализ (`go vet ./...`);
- сборка Go-приложения;
- сборка Docker-образа.