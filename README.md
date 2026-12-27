# Задача на менторство. Golang

## Задание 1
Написать HTTP-сервер, который принимает запрос от клиента принимает числа 'a', 'b' и символ '+ - / *' . К HTTP-обработчикам добавить CRUD-методы. Результат сохраняется в БД Postgres и возвращается клиенту.

## Задание 2
Написать сервис (поднимается через docker compose):
### 2.1 
Перенести в него БД и её методы, чтобы 1-ый сервис стал HTTP-gateway и передавал данные во 2-ой с persistence.
### 2.2
Коммуникация Service 1 - Service 2 происходит по шине сообщений. Изучить отличия брокеров и выбрать один.
### 2.3
Сервис 1 по ручке GET получает данные не из БД, а из Cервиса 2 по gRPC.

## Запуск

Из корня проекта запустите Docker Compose. Файл `.env` для этого не нужен.

```sh
docker compose up -d --build --wait
curl -i http://localhost:8080/healthz
```

Compose запускает `gateway`, `persistence`, PostgreSQL и NATS. При старте
`persistence` применяет встроенные миграции Goose. Команда `docker compose down`
останавливает сервисы, а данные PostgreSQL остаются в томе `pgdata`.

По умолчанию HTTP доступен на порту 8080. Для локальной разработки на
`127.0.0.1` опубликованы PostgreSQL (5435), NATS (4222) и мониторинг NATS (8222).
Порты HTTP и PostgreSQL можно изменить через `PORT` и `DB_PORT` в `.env`.
Внутри сети Compose сервисы используют порты 8080 и 5432 соответственно.

## HTTP API

| Метод | Путь | Результат |
| --- | --- | --- |
| POST | `/calculations` | `201` и сохранённый расчёт |
| GET | `/calculations/{id}` | `200` и расчёт по ID |
| GET | `/calculations?limit=20&offset=0` | `200` и список по убыванию ID |
| PUT | `/calculations/{id}` | `200` и пересчитанная запись с исходными ID и временем создания |
| DELETE | `/calculations/{id}` | `204` без тела ответа |

POST и PUT принимают числа `a`, `b` и строку `operation` со знаком `+`, `-`, `*` или `/`.
В примере замените `1` на `id` из ответа POST.

```sh
url=http://localhost:8080/calculations
curl -sS "$url" -H 'Content-Type: application/json' -d '{"a":7,"b":2,"operation":"/"}'
curl -sS "$url/1"
curl -sS -X PUT "$url/1" -H 'Content-Type: application/json' -d '{"a":4,"b":5,"operation":"*"}'
curl -sS "$url?limit=10&offset=0"
curl -i -X DELETE "$url/1"
```

Пример ответа POST

```json
{"id":1,"a":7,"b":2,"operation":"/","result":3.5,"created_at":"2026-01-01T10:00:00Z"}
```

Список содержит поля `items`, `limit` и `offset`. По умолчанию возвращаются первые
20 записей. Допустимы `limit` от 1 до 100 и неотрицательный `offset`.

- `400` — некорректный JSON, пропущенный операнд, неверный ID или параметры списка.
- `404` — запись не найдена.
- `422` — деление на ноль, неизвестная операция или переполнение.
- `503` — соединение с сервисом или брокером недоступно.
- `504` — gateway не получил ответ за 5 секунд.

## Как взаимодействуют сервисы

Только `persistence` выполняет вычисления и обращается к PostgreSQL.
Для POST, PUT и DELETE gateway отправляет команду в NATS на тему
`calculations.v1.commands` и ждёт ответа. Подписчики входят в группу
`persistence`, поэтому команду обрабатывает один экземпляр. Успешный ответ
поступает после выполнения SQL. Оба GET идут напрямую по gRPC на порт 50051.
Методы чтения описаны в [контракте Protobuf](api/calculation/v1/calculation.proto).

### Выбор брокера

| Брокер | Как подходит для задачи |
| --- | --- |
| [Core NATS](https://docs.nats.io/learn/core-nats/) | Встроенный механизм request-reply связывает команду с ответом на HTTP-запрос. |
| [RabbitMQ](https://www.rabbitmq.com/tutorials/tutorial-six-go) | Для RPC с очередью ответов клиент сопоставляет запросы и ответы по идентификатору корреляции. |
| [Kafka](https://kafka.apache.org/intro/) | Хранит поток событий и позволяет перечитывать его. В этом проекте история уже хранится в PostgreSQL. |

Выбран Core NATS. Клиенту нужен результат в рамках одного HTTP-запроса.
Брокер не хранит команды для отключённых подписчиков. При таймауте запись
могла уже попасть в БД, поэтому gateway не повторяет POST автоматически.

## Проверка и разработка

```sh
make build             # bin/gateway и bin/persistence
make test              # модульные тесты без внешних сервисов
make test-integration  # при запущенном Compose, без параллельной записи в тестовую БД
docker compose down
```

Для запуска обоих Go-процессов вне Docker скопируйте `.env.example` в `.env`,
запустите `docker compose up -d --wait database nats` и выполните `make build`.
В двух терминалах Bash загрузите переменные командой `set -a && source .env && set +a`,
затем запустите `./bin/persistence` и `./bin/gateway` соответственно.

Сгенерированные файлы Go входят в репозиторий. После изменения контракта
выполните `make proto` с установленными `protoc`, `protoc-gen-go` и `protoc-gen-go-grpc`.
