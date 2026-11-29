# File Storage Service

Go-сервис хранения файлов. Метаданные и задания хранятся в PostgreSQL, содержимое — на диске. API находится в `backend/`, каталог `frontend/` подготовлен для TypeScript.

## Запуск

Создайте на хосте каталог `./uploads` и файл с паролем PostgreSQL. На Linux при стандартном сопоставлении UID контейнеры приложения и миграций читают секрет как UID/GID `65532:65532`.

```sh
sudo install -d -o 65532 -g 65532 -m 0750 ./uploads
mkdir -p -m 0700 ./secrets
(umask 077; set -C; openssl rand -hex 32 > ./secrets/postgres_password)
sudo chown 65532:65532 ./secrets/postgres_password
sudo chmod 0400 ./secrets/postgres_password
docker compose up --build -d
curl http://localhost:8080/api/v1/files
```

Compose передаёт пароль PostgreSQL, Goose и API через secret. Путь к файлу на хосте задаётся в `POSTGRES_PASSWORD_FILE`. Для существующей базы используйте текущий пароль роли. Goose применяет миграции отдельным контейнером. Приложение работает под UID/GID `65532:65532` с корневой файловой системой только для чтения. Готовые файлы и временные данные multipart лежат в одном каталоге на хосте. Путь можно переопределить через `UPLOADS_HOST_DIR`. При обновлении развёрнутой версии дождитесь выполнения заданий загрузки и удаления перед остановкой старого приложения. Примеры переменных есть в [`.env.example`](.env.example).

Для локального запуска нужен Go 1.27.3. Задайте `POSTGRES_HOST`, `POSTGRES_DB`, `POSTGRES_USER` и пароль через `POSTGRES_PASSWORD` или `POSTGRES_PASSWORD_FILE`. Если заданы обе переменные, приложение использует `POSTGRES_PASSWORD`. Укажите один существующий каталог через `UPLOADS_DIR` и `TMPDIR`, примените миграции и выполните `go run ./cmd` из `backend/`. Приложение пишет JSON-логи в stdout. `LOG_FORMAT=console` включает читаемый вывод. При заданном `OTEL_EXPORTER_OTLP_ENDPOINT` или `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` трассы отправляются по OTLP/HTTP. `X-Trace-ID` связывает ответ с записью запроса в журнале.

## API

| Метод | Путь | Ответ |
| --- | --- | --- |
| GET | `/api/v1/files` | `200` и объект с массивом `data` и количеством `total` доступных файлов по текущим фильтрам. |
| POST | `/api/v1/files` | `200` и массив результатов в порядке multipart-поля `files`. |
| GET | `/api/v1/files/{id}/download` | `200` и содержимое во вложении. Для отсутствующего или ещё недоступного файла возвращается `404`. |
| DELETE | `/api/v1/files?ids=1,2,3` | `204` после перехода найденных файлов в `to_delete` и постановки заданий. Для повторного запроса, когда доступных файлов по этим ID уже нет, также возвращается `204`. |

Метаданные содержат `id`, `fileName`, `fileSize` в байтах, `uploadDate` в UTC и `mimeType`. DELETE принимает до 100 положительных ID.

Параметры списка

- `sort` принимает `uploadDate`, `fileName` или `fileSize`. `order` принимает `asc` или `desc`. По умолчанию файлы сортируются от новых к старым.
- `name` ищет подстроку без учёта регистра. `mime` фильтрует по типу, например `text/plain`. `from` и `to` задают диапазон в RFC 3339 с включительной нижней и исключительной верхней границей.
- `limit` принимает от 1 до 1000, по умолчанию 50. `offset` задаёт число пропускаемых записей и по умолчанию равен 0. При равных значениях сортировки порядок определяется по ID. Если страница пуста, API возвращает `data: []` и сохраняет полный `total` по фильтрам.

```sh
curl -F 'files=@first.txt' -F 'files=@second.txt' http://localhost:8080/api/v1/files
curl 'http://localhost:8080/api/v1/files?name=first&mime=text%2Fplain&sort=fileSize&order=asc'
curl -OJ http://localhost:8080/api/v1/files/1/download
curl -X DELETE 'http://localhost:8080/api/v1/files?ids=1,2'
```

POST обрабатывает файлы последовательно. Пустой файл получает `invalid_file`. Для каждого результата возвращаются `fileName`, `status`, ID при создании записи и код `error` при отказе. `loaded` означает, что файл доступен. `uploading` означает, что по ID создано задание восстановления. `failed` сопровождается кодом `file_too_large`, `invalid_file` или `upload_failed`. Ошибка запроса целиком, например превышение лимита multipart, возвращается HTTP-статусом 4xx.

Перед записью файла в одной транзакции создаются метаданные `uploading` и задание на восстановление. Содержимое записывается под именем UUID, а после успешной записи метаданные переходят в `loaded` и задание удаляется. После сбоя воркер сравнивает фактический размер с ожидаемым, доводит корректную запись до конца или удаляет остатки и метаданные. DELETE скрывает метаданные в транзакции, а воркер удаляет содержимое с диска. При потере ответа сервера повтор POST создаёт отдельную загрузку.

## Ограничения загрузки

| Переменная | По умолчанию |
| --- | --- |
| `UPLOAD_MAX_FILES` | 20 файлов |
| `UPLOAD_MAX_FILE_BYTES` | 256 МиБ на файл |
| `UPLOAD_MAX_BODY_BYTES` | 1 ГиБ на multipart-запрос, включая заголовки |

Multipart временно буферизуется в `uploads`. Временные данные удаляются при завершении запроса. После аварийной остановки в каталоге могут остаться временные файлы с префиксом `multipart-`.

## Тесты

```sh
make tools
make check
make test-race
```

Интеграционные тесты используют отдельную схему в PostgreSQL. Настройте URL тестовой базы и примените миграции.

```sh
export TEST_DATABASE_URL='postgres://file_storage:file_storage_dev@localhost:5432/file_storage_test?sslmode=disable'
GOOSE_DBSTRING="$TEST_DATABASE_URL" make migrate
make check
make test-race
```

`make fmt` форматирует код, `make mocks` обновляет моки. `make sqlc` генерирует Go-код адаптера из запросов в `backend/internal/adapter/postgres/sql` и миграций. Логи проверок находятся в `.logs/`.
