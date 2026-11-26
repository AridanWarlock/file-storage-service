# File Storage Service

Сервис хранения файлов на Go. Метаданные лежат в PostgreSQL, содержимое файлов — на диске. Реализация API находится в `backend/`. Каталог `frontend/` зарезервирован для интерфейса на TypeScript.

## Запуск

```sh
docker compose up --build -d
curl http://localhost:8080/api/files
```

Compose запускает PostgreSQL, применяет миграции через Goose и поднимает API. База использует том Docker `postgres`, файлы сохраняются в `./uploads`. Для переопределения настроек скопируйте [`.env.example`](.env.example) в `.env`. API доступен по локальному адресу. Для запуска контейнера с другим UID/GID задайте `FSS_USER` и укажите существующую директорию, доступную этому пользователю на запись.

## API

| Метод | Путь | Ответ |
| --- | --- | --- |
| GET | `/api/files` | `200`, массив метаданных в порядке ID. Опциональны `afterId` и `limit` (от 1 до 1000). Без `limit` возвращаются все записи после курсора или весь список. |
| POST | `/api/files` | `201`, массив метаданных загруженных файлов. Поле `files` передаётся в `multipart/form-data`. |
| GET | `/api/files/{id}/download` | Файл с исходным именем во вложении. `404`, если отсутствует запись или содержимое. |
| DELETE | `/api/files` | `200`, результат для каждого уникального ID. Тело запроса — JSON-массив из 1–100 положительных целых ID. |

Метаданные содержат `id`, `fileName`, `fileSize` (в байтах), `uploadDate` (UTC) и `mimeType`. Один запрос может загрузить до 10 файлов, до 20 МиБ каждый. Лимит всего multipart-запроса — 64 МиБ.

```sh
curl -F 'files=@first.txt' -F 'files=@second.txt' http://localhost:8080/api/files
curl -OJ http://localhost:8080/api/files/1/download
curl -X DELETE -H 'Content-Type: application/json' -d '[1,999]' http://localhost:8080/api/files
```

Пример ответа на удаление

```json
{"deletedIds":[1],"errors":[{"id":999,"code":"not_found"}]}
```

`not_found` означает, что записи с таким ID нет. `content_missing` означает, что файла на диске уже нет, а оставшаяся запись удалена. `delete_failed` указывает на ошибку работы с хранилищем для этого ID. Повторяющиеся ID обрабатываются один раз.

## Разработка и тесты

Для приложения нужен Go 1.25 или новее. Для локальной сборки инструментов используется Go 1.27, как в CI и Dockerfile.

```sh
make tools
make check
make test-race
```

`make check` проверяет формат, запускает линтер и тесты. `make fmt` форматирует код, `make mocks` обновляет моки. Логи проверок доступны в `.logs/`.

Интеграционные тесты запускаются с реальным PostgreSQL. Укажите URL тестовой базы, доступной с хоста. Тесты создают и удаляют собственную схему.

```sh
export TEST_DATABASE_URL='postgres://file_storage:file_storage_dev@localhost:5432/file_storage_test?sslmode=disable'
GOOSE_DBSTRING="$TEST_DATABASE_URL" make migrate
make check
make test-race
```

При локальном запуске API задайте `DATABASE_URL` или параметры окружения `PG*`. По умолчанию Go-сервис слушает `:8080` и складывает файлы в `uploads/` относительно рабочей директории. Переопределить можно через `HTTP_ADDRESS` и `UPLOADS_DIR`.

```sh
cd backend
go build -o ../.bin/file-storage ./cmd
go run ./cmd
```

[Архитектура и согласованность хранения](docs/architecture.md)
