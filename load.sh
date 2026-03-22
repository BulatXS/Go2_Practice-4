#!/usr/bin/env bash

set -e

BASE_URL="http://localhost:8082"
AUTH_OK="Authorization: Bearer demo-token"
AUTH_BAD="Authorization: Bearer wrong-token"

echo "== Создание задач =="
for i in {1..20}; do
  curl -s -X POST "$BASE_URL/v1/tasks" \
    -H "Content-Type: application/json" \
    -H "$AUTH_OK" \
    -H "X-Request-ID: load-post-$i" \
    -d "{\"title\":\"task-$i\",\"description\":\"load test\",\"due_date\":\"2026-01-12\"}" > /dev/null
done

echo "== GET список задач =="
for i in {1..50}; do
  curl -s "$BASE_URL/v1/tasks" \
    -H "$AUTH_OK" \
    -H "X-Request-ID: load-get-list-$i" > /dev/null
done

echo "== GET задача по id =="
for i in {1..20}; do
  curl -s "$BASE_URL/v1/tasks/t_001" \
    -H "$AUTH_OK" \
    -H "X-Request-ID: load-get-item-$i" > /dev/null
done

echo "== PATCH задача =="
for i in {1..15}; do
  curl -s -X PATCH "$BASE_URL/v1/tasks/t_001" \
    -H "Content-Type: application/json" \
    -H "$AUTH_OK" \
    -H "X-Request-ID: load-patch-$i" \
    -d "{\"title\":\"patched-$i\",\"done\":true}" > /dev/null
done

echo "== DELETE несуществующей/существующей задачи =="
for i in {1..5}; do
  curl -s -X DELETE "$BASE_URL/v1/tasks/t_020" \
    -H "$AUTH_OK" \
    -H "X-Request-ID: load-delete-$i" > /dev/null
done

echo "== Ошибки 401 =="
for i in {1..30}; do
  curl -s "$BASE_URL/v1/tasks" \
    -H "$AUTH_BAD" \
    -H "X-Request-ID: load-401-$i" > /dev/null
done

echo "== Ошибки 404 GET item =="
for i in {1..20}; do
  curl -s "$BASE_URL/v1/tasks/not_found_$i" \
    -H "$AUTH_OK" \
    -H "X-Request-ID: load-404-$i" > /dev/null
done

echo "== Готово =="