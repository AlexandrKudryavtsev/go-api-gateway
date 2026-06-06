# Техническое задание

## Проект

Разработать API Gateway на Go, который принимает HTTP-запросы от клиентов и маршрутизирует их в разные backend-сервисы по правилам из конфигурации.

---

## Цель проекта

Научиться проектировать gateway-сервис, который объединяет:

* reverse proxy;
* routing;
* middleware;
* authentication;
* rate limiting;
* request logging;
* graceful shutdown;
* health checks.

---

## Основной сценарий

Клиент отправляет запрос в API Gateway:

`GET /api/users/123`

Gateway находит маршрут:

`/api/users/* -> users-service`

И проксирует запрос в соответствующий backend:

`http://localhost:9001/users/123`

---

## Требования

### 1. HTTP-сервер

Gateway должен запускать HTTP-сервер на порту из конфигурации.

Сервер должен поддерживать:

* GET
* POST
* PUT
* PATCH
* DELETE

Необходимо настроить:

* read timeout;
* write timeout;
* idle timeout;
* shutdown timeout.

---

### 2. Конфигурация

Конфигурация должна загружаться из YAML-файла.

Минимальные секции:

* server;
* routes;
* services;
* auth;
* rate_limit;
* logger.

Пример:

```yaml
server:
  port: 8080
  read_timeout: "5s"
  write_timeout: "10s"
  idle_timeout: "60s"
  shutdown_timeout: "5s"

routes:
  - path_prefix: "/api/users"
    service: "users-service"
    strip_prefix: "/api/users"
    auth_required: true
    rate_limit:
      enabled: true
      requests_per_minute: 100

  - path_prefix: "/api/orders"
    service: "orders-service"
    strip_prefix: "/api/orders"
    auth_required: true
    rate_limit:
      enabled: true
      requests_per_minute: 50

services:
  - name: "users-service"
    url: "http://localhost:9001"
    health_path: "/health"

  - name: "orders-service"
    url: "http://localhost:9002"
    health_path: "/health"

auth:
  enabled: true
  type: "api_key"
  header: "X-API-Key"
  keys:
    - "dev-key-1"
    - "dev-key-2"

logger:
  format: "text"
  level: "debug"
  add_source: false
```

---

### 3. Routing

Gateway должен выбирать backend-сервис по `path_prefix`.

Примеры:

`/api/users/123` должен идти в `users-service`.

`/api/orders/555` должен идти в `orders-service`.

Если маршрут не найден, вернуть:

HTTP 404 Not Found

---

### 4. Path Rewrite

Если у маршрута указан `strip_prefix`, gateway должен удалить этот префикс перед отправкой запроса в backend.

Пример:

Входящий запрос:

`/api/users/123`

Настройки:

`strip_prefix: "/api/users"`

Запрос в backend:

`/123`

Если после удаления префикса путь пустой, отправлять `/`.

---

### 5. Reverse Proxy

Для каждого service должен быть создан reverse proxy.

Gateway не должен создавать reverse proxy на каждый запрос.

Если backend недоступен, вернуть:

HTTP 502 Bad Gateway

---

### 6. Authentication

Реализовать простую API Key авторизацию.

Если `auth.enabled = true` и у route стоит `auth_required = true`, gateway должен проверить заголовок из конфига.

Пример:

`X-API-Key: dev-key-1`

Если ключ отсутствует или неверный:

HTTP 401 Unauthorized

---

### 7. Rate Limiting

Реализовать простой in-memory rate limiter.

Минимальный вариант:

* лимит задается на route;
* лимит считается по API key;
* если API key отсутствует, считать по IP клиента;
* окно — 1 минута.

Если лимит превышен:

HTTP 429 Too Many Requests

---

### 8. Health Checks

Gateway должен проверять доступность backend-сервисов.

Проверка:

`GET <service_url><health_path>`

Если сервис отвечает HTTP 200, он считается healthy.

Если сервис unhealthy, gateway не должен проксировать запросы в него и должен возвращать:

HTTP 503 Service Unavailable

---

### 9. Logging

Использовать `log/slog`.

Логировать:

* старт приложения;
* остановку приложения;
* зарегистрированные routes;
* зарегистрированные services;
* ошибки проксирования;
* изменение health-состояния service;
* отказ авторизации;
* срабатывание rate limit.

Не логировать каждый успешный health check.

---

### 10. Graceful Shutdown

При SIGINT или SIGTERM gateway должен:

* перестать принимать новые соединения;
* завершить текущие запросы;
* остановить health checker;
* корректно завершить приложение.

---

## Нефункциональные требования

### Потокобезопасность

Проект должен корректно работать при параллельной нагрузке.

Не допускаются:

* data race;
* неконсистентное состояние health status;
* некорректные счетчики rate limiter.

Проверка:

```bash
go test -race ./...
```

---

### Производительность

Gateway должен выдерживать минимум 1000 параллельных запросов на локальной машине при простых backend-сервисах.

---

### Расширяемость

Архитектура должна позволять добавить позже:

* JWT authentication;
* per-service timeout;
* retry policy;
* circuit breaker;
* metrics;
* OpenTelemetry tracing.

---

## Критерии приемки

Проект считается завершенным, если:

1. Gateway запускается из YAML-конфига.
2. Запросы маршрутизируются по `path_prefix`.
3. Path rewrite работает корректно.
4. Reverse proxy создается один раз на service.
5. API key authentication работает для protected routes.
6. Public routes могут работать без авторизации.
7. Rate limiting ограничивает запросы по API key или IP.
8. Health checker исключает unhealthy services.
9. После восстановления service снова принимает трафик.
10. SIGINT/SIGTERM корректно завершают приложение.
11. `go test -race ./...` проходит без data race.

---

## Рекомендуемые этапы реализации

### Этап 1

HTTP-сервер, конфиг, graceful shutdown.

### Этап 2

Service registry и reverse proxy по service name.

### Этап 3

Router по `path_prefix`.

### Этап 4

Path rewrite.

### Этап 5

API key authentication middleware.

### Этап 6

Rate limiter middleware.

### Этап 7

Health checker.

### Этап 8

Structured logging.

### Этап 9

Тесты и README.
