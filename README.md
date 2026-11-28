# File Storage Service

Go-сервис хранения файлов. Метаданные и задания хранятся в PostgreSQL, содержимое — на диске. API находится в `backend/`, каталог `frontend/` подготовлен для TypeScript.

## Запуск

Создайте каталог `./uploads` на хосте и предоставьте UID/GID `65532:65532` право записи. На Linux при стандартном сопоставлении UID это можно сделать один раз перед первым запуском.

```sh
sudo install -d -o 65532 -g 65532 -m 0750 ./uploads
docker compose up --build -d
curl http://localhost:8080/api/v1/files
```

Compose поднимает PostgreSQL, применяет миграции отдельным контейнером Goose и запускает API. Приложение работает под UID/GID `65532:65532` с корневой файловой системой только для чтения. Готовые файлы и временные данные multipart лежат в одном каталоге на хосте. Путь можно переопределить через `UPLOADS_HOST_DIR`. При переходе с именованного тома перенесите из него данные в этот каталог перед запуском. Примеры переменных есть в [`.env.example`](.env.example).

Для локального запуска нужен Go 1.27.3. Задайте `POSTGRES_HOST`, `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, укажите один существующий каталог через `UPLOADS_DIR` и `TMPDIR`, примените миграции и выполните `go run ./cmd` из `backend/`. Приложение пишет JSON-логи в stdout. `LOG_FORMAT=console` включает читаемый вывод. При заданном `OTEL_EXPORTER_OTLP_ENDPOINT` или `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` трассы отправляются по OTLP/HTTP. `X-Trace-ID` связывает ответ с записью запроса в журнале.

## API

| Метод | Путь | Ответ |
| --- | --- | --- |
| GET | `/api/v1/files` | `200` и массив файлов в состоянии `loaded`. |
| POST | `/api/v1/files` | `200` и массив результатов в порядке multipart-поля `files`. |
| GET | `/api/v1/files/{id}/download` | `200` и содержимое во вложении. Для отсутствующего или ещё недоступного файла возвращается `404`. |
| DELETE | `/api/v1/files?ids=1,2,3` | `204` после перехода найденных файлов в `to_delete` и постановки заданий. Если ни один ID не соответствует доступному файлу, возвращается `404`. |

Метаданные содержат `id`, `fileName`, `fileSize` в байтах, `uploadDate` в UTC и `mimeType`. DELETE принимает до 100 положительных ID.

Параметры списка

- `sort` принимает `uploadDate`, `fileName` или `fileSize`. `order` принимает `asc` или `desc`. По умолчанию файлы сортируются от новых к старым.
- `name` ищет подстроку без учёта регистра. `mime` фильтрует по типу, например `text/plain`. `from` и `to` задают диапазон в RFC 3339 с включительной нижней и исключительной верхней границей.
- `limit` принимает от 1 до 1000, по умолчанию 50. Если есть следующая страница, сервер возвращает `X-Next-Cursor`. Передайте его значение как `cursor` с той же сортировкой и фильтрами. При равных значениях сортировки порядок определяется по ID.

```sh
curl -F 'files=@first.txt' -F 'files=@second.txt' http://localhost:8080/api/v1/files
curl 'http://localhost:8080/api/v1/files?name=first&mime=text%2Fplain&sort=fileSize&order=asc'
curl -OJ http://localhost:8080/api/v1/files/1/download
curl -X DELETE 'http://localhost:8080/api/v1/files?ids=1,2'
```

POST обрабатывает файлы последовательно. Для каждого результата возвращаются `fileName`, `status`, ID при создании записи и код `error` при отказе. `loaded` означает, что файл доступен. `uploading` означает, что по ID создано задание восстановления. `failed` сопровождается кодом `file_too_large`, `invalid_file` или `upload_failed`. Ошибка запроса целиком, например превышение лимита multipart, возвращается HTTP-статусом 4xx.

Перед записью файла в одной транзакции создаются метаданные `uploading` и задание с дедлайном. При успехе метаданные переходят в `loaded`, срок истечения очищается, задание удаляется. После сбоя воркер сравнивает фактический размер с ожидаемым, доводит корректную запись до конца или удаляет остатки и метаданные. DELETE скрывает метаданные в транзакции, а воркер удаляет содержимое с диска. При потере ответа сервера повтор POST создаёт отдельную загрузку.

## Ограничения загрузки

| Переменная | По умолчанию |
| --- | --- |
| `UPLOAD_MAX_FILES` | 20 файлов |
| `UPLOAD_MAX_FILE_BYTES` | 256 МиБ на файл |
| `UPLOAD_MAX_BODY_BYTES` | 1 ГиБ на multipart-запрос, включая заголовки |
| `UPLOAD_MAX_CONCURRENT` | 2 активных запроса на процесс |

Слот резервируется до чтения тела. При исчерпании слотов API возвращает `429` с `Retry-After`. Multipart временно буферизуется в `uploads`. Временные данные удаляются при завершении запроса. Для буфера нужен объём до произведения числа слотов на лимит запроса сверх места для готовых файлов и файловых операций. При аварийной остановке временные multipart-файлы могут остаться в `uploads`.

Для публичного развёртывания ограничивайте скорость новых загрузок и число активных запросов на reverse proxy по пользователю и на весь сервис. На NGINX для этого подходят `limit_req` и `limit_conn`. Согласуйте `client_max_body_size` с лимитом API и настройте `client_body_timeout` для пауз при передаче. При большом распределённом потоке применяйте защиту на внешнем периметре, до входящего канала приложения. [Лимиты запросов NGINX](https://nginx.org/en/docs/http/ngx_http_limit_req_module.html) · [Лимиты соединений NGINX](https://nginx.org/en/docs/http/ngx_http_limit_conn_module.html) · [Лимит тела и таймаут NGINX](https://nginx.org/en/docs/http/ngx_http_core_module.html#client_max_body_size) · [Защита Cloudflare от DDoS](https://developers.cloudflare.com/ddos-protection/)

Перед выбором внешнего прокси проверьте его лимит тела запроса. В частности, лимит Cloudflare зависит от плана и может быть меньше 1 ГиБ. Если большие загрузки станут основным трафиком, прямой multipart в объектное хранилище по подписанным URL позволит передавать данные мимо Go-сервиса. API в такой схеме выдаёт разрешение и подтверждает завершение. [Размер запроса в Cloudflare](https://developers.cloudflare.com/support/troubleshooting/http-status-codes/4xx-client-error/error-413/) · [Подписанные URL в S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/using-presigned-url.html) · [Multipart upload в S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/mpuoverview.html)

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

`make fmt` форматирует код, `make mocks` обновляет моки. Логи проверок находятся в `.logs/`.
