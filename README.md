# File Storage Service

Веб-приложение для загрузки, просмотра, скачивания и удаления файлов. Метаданные хранятся в PostgreSQL 17, содержимое — в каталоге `uploads/` на хосте. Схема базы создаётся миграциями из `backend/migrations/`.

## Запуск

Установите Docker Compose v2, `make`, `openssl` и `curl`. В корне репозитория выполните:

```sh
make up
```

Откройте [веб-интерфейс](http://localhost:5173). API также доступен на [localhost:8080](http://localhost:8080/api/v1/files).

Команда собирает образы, создаёт каталог загрузок и файлы Docker secrets для имени базы, пользователя и пароля PostgreSQL, применяет миграции и ждёт готовности API. При повторном запуске файлы и данные PostgreSQL сохраняются. Настройки можно переопределить в `.env` по примеру [`.env.example`](.env.example). По умолчанию доступны 20 файлов за запрос, до 256 МиБ на файл и до 1 ГиБ на multipart-запрос. После изменения лимитов снова выполните `make up`.

Для остановки выполните `docker compose down`. Логи бэкенда доступны через `docker compose logs -f app`.

Для отдельного запуска фронтенда соберите образ один раз и передайте адрес API при запуске контейнера:

```sh
docker build -t fss-frontend frontend
docker run --rm -p 127.0.0.1:5173:8080 \
  -e API_UPSTREAM=https://api.example.com fss-frontend
```

`API_UPSTREAM` — адрес без пути, доступный из контейнера. Nginx проверяет сертификат HTTPS по системным CA и разрешает DNS-имя при запуске. При смене IP перезапустите контейнер. Для API на хосте опубликуйте его порт на адресе, доступном контейнеру. Compose по умолчанию публикует Go-порт только на loopback. Если у API изменены лимиты загрузки, передайте контейнеру фронтенда те же `UPLOAD_MAX_*` при запуске.

Если Docker нашёл том PostgreSQL от старого запуска, для него нужен исходный файл пароля. Укажите путь через `POSTGRES_PASSWORD_FILE`. Чтобы поднять отдельную пустую базу для нового клона, задайте другое имя Compose-проекта. Если старый экземпляр ещё работает, используйте свободные порты.

```sh
COMPOSE_PROJECT_NAME=fss-fresh HTTP_PORT=8081 FRONTEND_PORT=5174 make up
```

## API

| Метод | Путь | Запрос и ответ |
| --- | --- | --- |
| GET | `/api/v1/files` | `200`, страница `{data, total}`. Поддерживаются `limit`, `offset`, `order`, сортировка `sort=uploadDate\|fileName\|fileSize\|mimeType` и фильтры `name`, `mime`, `from`, `to`. |
| POST | `/api/v1/files` | Multipart-поле `files` с одним или несколькими файлами. Возвращает `200` с результатом по каждому файлу. |
| GET | `/api/v1/files/{id}/download` | Файл с исходным именем во вложении. При отсутствии файла возвращается `404`. |
| DELETE | `/api/v1/files` | JSON `{"ids":[1,2]}`. Возвращает `200` с результатом по каждому ID, включая `not_found` для отсутствующих файлов. |

## Проверки

Для бэкенда понадобится Go 1.27.3:

```sh
make tools
make check
make test-race
```

Для запуска интеграционных тестов PostgreSQL укажите URL отдельной тестовой базы через `TEST_DATABASE_URL`. Примените миграции командой `GOOSE_DBSTRING="$TEST_DATABASE_URL" make migrate` и повторите `make check`. Тесты используют временные схемы в этой базе.

Для фронтенда понадобится Node.js 24:

```sh
cd frontend
npm ci
npm run lint
npm test
npm run build
```

Для браузерных тестов выполните `npx playwright install chromium` и `npm run test:browser` из `frontend/`.

Для локальной разработки с отдельным API запустите `API_TARGET=http://127.0.0.1:8080 npm run dev` из `frontend/`. Лимиты можно переопределить через `VITE_UPLOAD_MAX_*`.
