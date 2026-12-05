# ЛР-6. Сервис оценки кредитных заявок

[![CI](https://github.com/ifmo-slackers-2/pr-6/actions/workflows/ci.yml/badge.svg)](https://github.com/ifmo-slackers-2/pr-6/actions/workflows/ci.yml)

Отправляем заявку на `POST /v1/credit-applications/evaluate`. Сервис получает кредитные данные по `applicantId`, рассчитывает решение и записывает его в PostgreSQL. Если отправить заявку повторно с тем же `applicationId`, в истории появится ещё одна запись

## Запуск

```bash
docker compose up -d --build api
```

API доступен на `http://127.0.0.1:8080`. Compose поднимает PostgreSQL и применяет миграцию. Credit Score Service запускаем отдельно. По умолчанию API ищет его по `host.docker.internal:50051`. Другой адрес задаём через `CREDIT_SCORE_ADDR`

Остановить стенд можно командой `docker compose down`

## Тесты

Нужны Go 1.25.5 и Make. Для `make check` также нужны Buf и golangci-lint v2

| Команда | Что проверяем |
| --- | --- |
| `make test-unit` | Правила оценки заявки |
| `make test-api` | HTTP API с подменами кредитного клиента и хранилища |
| `make test-contract` | gRPC-запросы и ответы на заглушке. |
| `make test-system` | API и записи в PostgreSQL. Кредитные данные отдаёт gRPC-заглушка |

`make check` запускает линтер, проверку Protobuf и первые три набора тестов. Для системных тестов сначала поднимаем БД

```bash
make db-up
make test-system
```

## CI

GitHub Actions запускается на каждый PR и push в `main` ([workflow](.github/workflows/ci.yml)). Джоб `lint` гоняет golangci-lint и `buf lint`. Джоб `tests` поднимает PostgreSQL как сервис и по очереди запускает unit, API, contract и system тесты, а в конце весь набор с `-race`

## Pull requests и TDD

- Правила оценки и unit-тесты. Red `91f4b76`, Green `21cdf7a`, Refactor `cbdacd4`. [PR #1](https://github.com/ifmo-slackers-2/pr-6/pull/1)
- HTTP API и gRPC. Contract Red `bba614f`, Green `1af88bb`. API Red `56449c4`, Green `bdc84f5`. Refactor `c925760`. [PR #2](https://github.com/ifmo-slackers-2/pr-6/pull/2)
- История оценок и System. Red `06c94eb`, Green `e863bf5`, Refactor `b9f3e9b`. [PR #3](https://github.com/ifmo-slackers-2/pr-6/pull/3)
- CI: линтер и все четыре вида тестов в GitHub Actions. [PR #4](https://github.com/ifmo-slackers-2/pr-6/pull/4)

## Итог

Итоговый коммит с кодом и CI: `b544a3a` ([запуск CI](https://github.com/ifmo-slackers-2/pr-6/actions/runs/47578327046), все проверки зелёные)
