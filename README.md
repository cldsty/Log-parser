# Log Parser

Go-микросервис для парсинга диагностических InfiniBand-логов из zip-архивов. Сервис извлекает данные о сетевых узлах и портах, сохраняет результат в PostgreSQL и предоставляет REST API для получения метаданных, топологии и информации об отдельных сущностях.

## Возможности

- обработка архивов из директории `data/`;
- парсинг файлов `ibdiagnet2.db_csv` и `ibdiagnet2.sharp_an_info`;
- сохранение результатов в PostgreSQL;
- построение базовой топологии `node -> port`;
- REST API для запуска парсинга и чтения сохраненных данных;
- автоматическое применение миграций при старте;
- структурное логирование в stdout;
- запуск приложения и базы данных через Docker Compose.

## Быстрый старт

Положите zip-архив с логом в директорию `data/`.

```bash
docker compose up -d
```

Проверьте состояние контейнеров и API:

```powershell
docker compose ps
curl.exe http://localhost:8080/healthz
curl.exe http://localhost:8080/readyz
```

Запустите парсинг архива:

```powershell
curl.exe -X POST http://localhost:8080/api/v1/parse/ -H "Content-Type: application/json" -d '{\"path\":\"/app/data/log.zip\"}'
```

Пример ответа:

```json
{
  "log_id": 1,
  "status": "parsed"
}
```

## Формат архива

Архив должен быть доступен приложению через директорию `data/`. При запуске через Docker Compose локальная директория `./data` монтируется в контейнер как `/app/data`.

Ожидаемая структура:

```text
log.zip
└── log/
    ├── ibdiagnet2.db_csv
    └── ibdiagnet2.sharp_an_info
```

Для локального файла `./data/log.zip` путь в API будет:

```text
/app/data/log.zip
```

Если архив поврежден, обязательный файл отсутствует или содержимое имеет неверный формат, сервис отклонит обработку и сохранит ошибку в записи лога.

## API

| Метод | Путь | Описание |
|---|---|---|
| `POST` | `/api/v1/parse/` | запустить парсинг архива |
| `GET` | `/api/v1/logs` | получить список последних логов |
| `GET` | `/api/v1/log/{log_id}` | получить метаданные лога |
| `GET` | `/api/v1/topology/{log_id}` | получить граф топологии |
| `GET` | `/api/v1/node/{node_id}` | получить данные узла |
| `GET` | `/api/v1/port/{node_id}` | получить порты узла |
| `GET` | `/healthz` | проверить, что HTTP-сервис запущен |
| `GET` | `/readyz` | проверить готовность сервиса и доступность БД |

Примеры запросов:

```powershell
curl.exe http://localhost:8080/api/v1/logs
curl.exe http://localhost:8080/api/v1/log/1
curl.exe http://localhost:8080/api/v1/topology/1
curl.exe http://localhost:8080/api/v1/node/1
curl.exe http://localhost:8080/api/v1/port/1
```

## Топология

Сервис строит базовый граф на основе данных `nodes` и `ports`.

Вершины:

- `node` - сетевой узел;
- `port` - порт узла.

Связи:

- `owns` - узел владеет портом.

Пример:

```text
node:0xswitch1 -> port:0xswitch1:33
```

Физические связи `port -> port` не строятся, потому что в доступных логах нет явных полей соседнего узла или соседнего порта.

## База данных

Данные сохраняются в PostgreSQL. Миграции находятся в [migrations](migrations) и применяются автоматически при старте приложения.

Основные таблицы:

- `logs`
- `nodes`
- `ports`
- `nodes_info`
- `switches`
- `sharp_infos`

Связи между таблицами реализованы через foreign keys.

## Конфигурация

| Переменная | По умолчанию | Описание |
|---|---:|---|
| `DATABASE_URL` | задается в `docker-compose.yml` | строка подключения к PostgreSQL |
| `PORT` | `8080` | порт HTTP-сервера |
| `LOG_LEVEL` | `info` | уровень логирования: `debug`, `info`, `warn`, `error` |
| `DATA_DIR` | `/app/data` | директория с zip-архивами |

## Разработка

Запуск тестов и статической проверки:

```bash
go test ./...
go vet ./...
```

Postman-коллекция для ручной проверки API находится в [postman_collection.json](postman_collection.json).

## Остановка

```bash
docker compose down
```

Остановка с удалением данных PostgreSQL:

```bash
docker compose down -v
```
