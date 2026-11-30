# Cinema Booking

API для бронирования мест в кинотеатре на Go. Пользователи могут зарегистрироваться, выбрать сеанс, забронировать место и отменить бронь. Администраторы управляют фильмами, залами и расписанием сеансов.

Проект состоит из трёх микросервисов:

| Сервис | Что делает | Порт |
|---|---|---|
| Auth | Регистрация, вход, JWT и роли пользователей | 8081 |
| Movie | Фильмы, залы с местами и расписание сеансов | 8082 |
| Booking | Бронирование, отмена, свои брони и занятые места | 8083 |

У каждого свой Go-модуль, Dockerfile, миграции и база: `auth_db`, `movie_db`, `booking_db`. Локально все три базы работают в одном PostgreSQL.

Auth выдаёт JWT, остальные сервисы проверяют подпись публичным RSA-ключом. При бронировании Booking запрашивает у Movie сеанс и места по HTTP, а саму бронь сохраняет в своей базе.

## Как это работает

Администратор создаёт фильм, зал и сеанс, затем публикует его. При составлении расписания Movie блокирует строку зала в транзакции и проверяет пересечения. После публикации менять и удалять сеанс нельзя.

Пользователь бронирует одно место на сеанс. От двойного бронирования защищает уникальный индекс в PostgreSQL: два одновременных запроса не смогут занять одно место. Отмена доступна до начала сеанса — бронь остаётся в истории со статусом `cancelled`, а место снова свободно. Смотреть и отменять можно только свои брони.

Используются Go, стандартный `net/http`, PostgreSQL и pgx, JWT RS256, bcrypt, Docker Compose и golang-migrate.

## Запуск

Нужны Docker Compose, OpenSSL и CLI [golang-migrate](https://github.com/golang-migrate/migrate). Команды выполняются из корня проекта. Пароли в Compose предназначены для локальной разработки.

Сначала нужны RSA-ключи. Если они уже есть, этот шаг пропускается:

```bash
mkdir -p keys
openssl genrsa -out keys/private.pem 2048
openssl rsa -in keys/private.pem -pubout -out keys/public.pem
chgrp 10001 keys/private.pem
chmod 640 keys/private.pem
chmod 644 keys/public.pem
```

Приватный ключ подключается только к Auth. Каталог `keys` исключён из Git.

Запуск PostgreSQL:

```bash
docker compose up -d postgres
docker compose ps postgres
```

Дождитесь статуса `healthy`. На новом томе `auth_db` создаётся автоматически. Остальные роли и базы создайте один раз:

```bash
docker compose exec -T postgres psql -U postgres -d postgres <<'SQL'
CREATE ROLE movie_app LOGIN PASSWORD 'movie_local_password';
CREATE DATABASE movie_db OWNER movie_app;
CREATE ROLE booking_app LOGIN PASSWORD 'booking_local_password';
CREATE DATABASE booking_db OWNER booking_app;
SQL
```

Теперь миграции и запуск сервисов:

```bash
migrate -path auth/migrations -database 'postgres://postgres:local_password@localhost:5432/auth_db?sslmode=disable' up
migrate -path movie/migrations -database 'postgres://movie_app:movie_local_password@localhost:5432/movie_db?sslmode=disable' up
migrate -path booking/migrations -database 'postgres://booking_app:booking_local_password@localhost:5432/booking_db?sslmode=disable' up

docker compose up -d --build
docker compose logs --tail 20 auth movie booking
```

У каждого сервиса есть `GET /health`. Базы сохраняются в Docker volume; создание ролей повторять при обычном перезапуске не нужно.

## API

| Сервис | Маршруты |
|---|---|
| Auth | `POST /register`, `POST /login`, `GET /me` |
| Movie | `GET/POST /movies`, `GET/PUT/DELETE /movies/{id}` |
| Movie | `GET/POST /halls`, `GET /halls/{id}`, `GET /halls/{id}/seats` |
| Movie | `GET/POST /sessions`, `GET/PUT/DELETE /sessions/{id}`, `POST /sessions/{id}/publish` |
| Movie | `GET /sessions/{id}/seats`, `GET /admin/sessions`, `GET /admin/sessions/{id}` |
| Booking | `POST/GET /bookings`, `GET/DELETE /bookings/{id}`, `GET /sessions/{id}/booked-seats` |

Изменение каталога и расписания требует роли `admin`. Просмотр каталога и занятых мест публичный, работа со своими бронями требует `Authorization: Bearer <JWT>`.

