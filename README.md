# Практическое занятие №4
# Саттаров Булат Рамилевич ЭФМО-01-25
# Настройка Prometheus + Grafana для метрик. Интеграция с приложением

---

## 1. Добавленные метрики

В сервисе `tasks` реализованы следующие метрики:

### 1. http_requests_total (counter)
![http_requests_total (counter).png](docs/screenshots/http_requests_total%20%28counter%29.png)

Счётчик всех HTTP-запросов.

Labels:
- method — HTTP метод (GET, POST, PATCH, DELETE)
- route — маршрут (/v1/tasks, /v1/tasks/:id)
- status — HTTP статус ответа

### 2. http_request_duration_seconds (histogram)
![http_request_duration_seconds (histogram).png](docs/screenshots/http_request_duration_seconds%20%28histogram%29.png)

Гистограмма времени обработки запросов.

Labels:
- method — HTTP метод
- route — маршрут

Используется для расчёта p95 latency.

### 3. http_in_flight_requests (gauge)
![http_in_flight_requests (gauge).png](docs/screenshots/http_in_flight_requests%20%28gauge%29.png)

Количество активных запросов в данный момент.

Без labels.

---

## 2. Пример /metrics

![metrics endpoint.png](docs/screenshots/metrics%20endpoint.png)
---

## 3. Описание docker-compose и prometheus.yml

Для мониторинга используются два контейнера:
- `prometheus` — собирает метрики сервиса `tasks`
- `grafana` — визуализирует метрики в виде dashboard

### Файл `deploy/monitoring/docker-compose.yml`

```yaml
services:
  prometheus:
    image: prom/prometheus:latest
    container_name: pr4-prometheus
    ports:
      - "9090:9090"
    volumes:
      - ./prometheus.yml:/etc/prometheus/prometheus.yml:ro

  grafana:
    image: grafana/grafana:latest
    container_name: pr4-grafana
    ports:
      - "3000:3000"
    environment:
      - GF_SECURITY_ADMIN_USER=admin
      - GF_SECURITY_ADMIN_PASSWORD=admin
```

-	сервис prometheus запускается на порту 9090
-	в контейнер Prometheus монтируется локальный файл prometheus.yml, который содержит конфигурацию scrape targets
-	сервис grafana запускается на порту 3000
-	для Grafana задаются логин и пароль администратора: login: admin password: admin
- Таким образом, через docker compose up -d поднимается готовая связка мониторинга.

# Файл deploy/monitoring/prometheus.yml
```yaml
global:
  scrape_interval: 5s

scrape_configs:
  - job_name: "tasks"
    static_configs:
      - targets: ["host.docker.internal:8082"]
```

В конфигурации Prometheus задано:
### scrape_interval: 5s
Prometheus опрашивает endpoint с метриками каждые 5 секунд. Для учебной работы это удобно, так как изменения на графиках становятся видны практически сразу.
### job_name: "tasks"
Имя задания для сбора метрик. В интерфейсе Prometheus target будет отображаться как tasks.
### targets: ["host.docker.internal:8082"]
Prometheus, запущенный в Docker-контейнере, обращается к локально запущенному сервису tasks по адресу host.docker.internal:8082.

---

## 4. Grafana графики

### RPS
```
sum by (route) (
  rate(http_requests_total{route=~"^/v1/tasks$|^/v1/tasks/:id$"}[10s])
)
```

![rps.png](docs/screenshots/rps.png)


### Errors
![errors.png](docs/screenshots/errors.png)
```
sum by (status) (
  increase(http_requests_total{route=~"^/v1/tasks$|^/v1/tasks/:id$",status=~"4..|5.."}[5m])
)
```

### P95 latency

![latency.png](docs/screenshots/latency.png)
```
histogram_quantile(
  0.95,
  sum by (route, le) (
    rate(http_request_duration_seconds_bucket{route=~"^/v1/tasks$|^/v1/tasks/:id$"}[5m])
  )
)
```

---

## 5. Запуск

Auth:
```
AUTH_PORT=8081 AUTH_GRPC_PORT=50051 go run ./cmd/auth
```

Tasks:
```
TASKS_PORT=8082 AUTH_GRPC_ADDR=localhost:50051 go run ./cmd/tasks
```

Monitoring:
```
cd deploy/monitoring
docker compose up -d
```

---
