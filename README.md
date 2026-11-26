# File Storage Service

Go-сервис хранения файлов. Метаданные и задания хранятся в PostgreSQL, содержимое — на диске. `backend/` содержит API, каталог `frontend/` подготовлен для TypeScript.

## Запуск

```sh
docker compose up --build -d
curl http://localhost:8080/api/v1/files
```

Compose запускает PostgreSQL, применяет миграцию через Goose и поднимает API. База использует том `postgres`, файлы сохраняются в `./uploads`. Настройки Compose можно переопределить через [`.env.example`](.env.example). Для другого UID/GID задайте `FSS_USER` и укажите директорию с правом записи для этого пользователя.

Для локального запуска понадобится Go 1.27.3. Задайте `POSTGRES_HOST`, `POSTGRES_DB`, `POSTGRES_USER` и `POSTGRES_PASSWORD`, примените миграцию и запустите `go run ./cmd` из `backend/`. По умолчанию сервис слушает `:8080` и пишет JSON-логи в stdout. `HTTP_ADDRESS`, `UPLOADS_DIR`, `LOG_LEVEL` и `LOG_FORMAT` меняют эти настройки. Для локальной отладки можно выбрать `LOG_FORMAT=console`.

## API

| Метод | Путь | Ответ |
| --- | --- | --- |
| GET | `/api/v1/files` | `200` и массив опубликованных файлов. |
| POST | `/api/v1/files` | `202` и метаданные принятых файлов. Загрузка передаётся полем `files` в `multipart/form-data`. |
| GET | `/api/v1/files/{id}/download` | `200` и содержимое во вложении. Пока файл публикуется, возвращается `404`. |
| DELETE | `/api/v1/files?ids=1,2,3` | `204` после удаления найденных метаданных и постановки заданий на удаление. Если в списке нет ни одного существующего ID, возвращается `404`. |

Метаданные содержат `id`, `fileName`, `fileSize` в байтах, `uploadDate` в UTC и `mimeType`. В одном запросе можно передать до 10 файлов по 20 МиБ, всего до 64 МиБ с учётом multipart. DELETE принимает до 100 положительных ID.

Параметры списка

- `sort` принимает `uploadDate`, `fileName` или `fileSize`. `order` принимает `asc` или `desc`. По умолчанию файлы сортируются от новых к старым.
- `name` ищет подстроку в имени без учёта регистра. `mime` задаёт тип, например `text/plain`. `from` и `to` задают диапазон даты в RFC 3339. Нижняя граница включена, верхняя исключена.
- `limit` принимает от 1 до 1000, по умолчанию 50. `offset` пропускает строки в отсортированном результате. `afterId` ограничивает выборку по ID.

```sh
curl -F 'files=@first.txt' -F 'files=@second.txt' http://localhost:8080/api/v1/files
curl 'http://localhost:8080/api/v1/files?name=first&mime=text%2Fplain&sort=fileSize&order=asc'
curl -OJ http://localhost:8080/api/v1/files/1/download
curl -X DELETE 'http://localhost:8080/api/v1/files?ids=1,2'
```

Загрузка резервирует задания перед записью на диск, записывает временные файлы параллельно и фиксирует публикацию всей пачки в транзакции. Воркер публикует файлы, удаляет содержимое и очищает незавершённые записи. После остановки процесса задания с истёкшим сроком захвата становятся доступны снова. Повтор POST создаёт новую загрузку.

## Тесты

```sh
make tools
make check
make test-race
```

Интеграционные тесты используют отдельную схему в PostgreSQL. Настройте URL тестовой базы и примените миграцию.

```sh
export TEST_DATABASE_URL='postgres://file_storage:file_storage_dev@localhost:5432/file_storage_test?sslmode=disable'
GOOSE_DBSTRING="$TEST_DATABASE_URL" make migrate
make check
make test-race
```

`make fmt` форматирует код, `make mocks` обновляет моки. Логи проверок находятся в `.logs/`.
