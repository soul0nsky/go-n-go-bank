# go-n-go-bank

Итоговый проект по дисциплине "Язык программирования GO" (МИФИ, 2 семестр)
REST API банковского сервиса: счета, карты с PGP-шифрованием, переводы, кредиты с аннуитетным графиком
и авто-списанием, аналитика и прогноз баланса, интеграция с ЦБ РФ (SOAP) и SMTP

**Стек**: Go 1.26, PostgreSQL 17, Docker

---

## Содержание

- [Возможности](#возможности)
- [Архитектура](#архитектура)
- [Стек и библиотеки](#стек-и-библиотеки)
- [Быстрый старт](#быстрый-старт)
- [Конфигурация (env)](#конфигурация-env)
- [Эндпоинты API](#эндпоинты-api)
- [Примеры запросов (curl)](#примеры-запросов-curl)
- [Ручная проверка (сценарий)](#ручная-проверка-сценарий)
- [Пример логов](#пример-логов)
- [Безопасность](#безопасность)
- [Интеграции](#интеграции)
- [Шедулер](#шедулер)
- [Схема базы данных](#схема-базы-данных)
- [Тестирование](#тестирование)
- [Соответствие ТЗ (балльная карта)](#соответствие-тз-балльная-карта)

---

## Возможности

- Регистрация и аутентификация (JWT, срок 24 часа), проверка уникальности email и username
- Счета: создание, пополнение, списание, переводы между счетами в одной транзакции
- Карты: генерация номера по алгоритму Луна, хранение в PGP-шифре + HMAC, выдача CVV один раз
- Кредиты: расчет аннуитетного платежа, график погашения, авто-списание шедулером, штраф +10% за просрочку
- Аналитика: доходы и расходы за месяц, кредитная нагрузка, прогноз баланса на N дней (<=365)
- Интеграции: ключевая ставка ЦБ РФ (SOAP), email-уведомления (SMTP)
- Деньги - целые копейки (int64), без ошибок округления float

## Архитектура

Чистая архитектура (порты и адаптеры) Ядро (`core`) не зависит от инфраструктуры -
зависимости направлены внутрь, контракты задают порты, реализуют их адаптеры

```
cmd/bankd/                composition root: конфиг -> адаптеры -> сервисы -> роутер, graceful shutdown
internal/
  core/
    domain/               сущности, деньги (копейки), валидация, алгоритм Луна, аннуитет (decimal)
    port/                 интерфейсы-порты (репозитории, TxManager, CardCipher, RateProvider, Mailer, Logger)
    service/              бизнес-логика: auth, account, transfer, card, credit, analytics
  adapter/
    postgres/             репозитории на database/sql + lib/pq, транзакции, SELECT FOR UPDATE
    crypto/               bcrypt (пароли, CVV), HMAC-SHA256, PGP (gopenpgp, fail-fast)
    auth/                 JWT (выпуск и разбор токена)
    cbr/                  SOAP-клиент ЦБ РФ (etree)
    smtp/                 отправка email (go-mail) + NoopMailer
  transport/http/         gorilla/mux: роутер, middleware (JWT), обработчики, JSON-ответы
  platform/
    config/               чтение env (+ .env через godotenv)
    logger/               структурное логирование на logrus
    scheduler/            тикер 12ч: списание платежей, штрафы, уведомления
migrations/               6 таблиц + pgcrypto
scripts/genkeys/          генерация PGP-пары
```

Инвариант: `core/` не импортирует `adapter/`, `transport/`, `platform/`

## Стек и библиотеки

- Go 1.26 (можно от 1.23+)
- PostgreSQL 17 + расширение pgcrypto (в Docker)
- gorilla/mux - маршрутизация
- lib/pq - драйвер PostgreSQL (database/sql)
- golang-jwt/jwt/v5 - JWT
- sirupsen/logrus - логирование
- golang.org/x/crypto/bcrypt - хеширование паролей и CVV
- ProtonMail/gopenpgp/v2 - PGP-шифрование данных карт
- beevik/etree - разбор XML-ответа ЦБ РФ
- go-mail/mail/v2 - отправка email
- shopspring/decimal - точная кредитная математика (аннуитет, проценты)
- go-playground/validator/v10 - валидация по тегам
- joho/godotenv - локальная загрузка .env

## Быстрый старт

Требуется Go 1.23+ и Docker

```bash
# 1. Поднять PostgreSQL 17 (миграции применяются автоматически при инициализации)
make up

# 2. Сгенерировать PGP-ключи в ./secrets
make keys

# 3. Подготовить конфигурацию
cp .env.example .env        # при необходимости отредактировать секреты

# 4. Запустить сервер
make run                    # слушает :8080
```

Цели Makefile: `up down migrate keys run build test race fmt vet tidy`

## Конфигурация (env)

Секреты берутся только из окружения (локально - из `.env`, который в `.gitignore`)
Отсутствие обязательных переменных приводит к падению на старте (fail-fast)

| Переменная | Назначение | По умолчанию |
|---|---|---|
| `APP_PORT` | порт HTTP-сервера | `8080` |
| `DB_DSN` | строка подключения PostgreSQL (обязательна) | - |
| `JWT_SECRET` | секрет подписи JWT (обязателен) | - |
| `HMAC_SECRET` | секрет HMAC-SHA256 для номера карты (обязателен) | - |
| `PGP_PRIVATE_KEY_PATH` | путь до приватного PGP-ключа | `./secrets/private.asc` |
| `PGP_PUBLIC_KEY_PATH` | путь до публичного PGP-ключа | `./secrets/public.asc` |
| `PGP_PASSPHRASE` | парольная фраза ключа (если есть) | пусто |
| `SMTP_HOST` | хост SMTP (пусто - письма логируются как пропущенные) | пусто |
| `SMTP_PORT` `SMTP_USER` `SMTP_PASS` | параметры SMTP | `587` / - / - |
| `CBR_MARGIN` | маржа банка к ставке ЦБ, проц. пунктов | `5` |
| `CBR_FALLBACK_RATE` | запасная ключевая ставка, если ЦБ недоступен | `16` |
| `LOG_LEVEL` | уровень logrus (`trace..error`) | `info` |

## Эндпоинты API

Публичные:

| Метод | Путь | Назначение |
|---|---|---|
| POST | `/register` | регистрация |
| POST | `/login` | аутентификация, выдача JWT |
| GET | `/health` | проверка живости |

Защищенные (заголовок `Authorization: Bearer <JWT>`):

| Метод | Путь | Назначение |
|---|---|---|
| POST | `/accounts` | создать счет |
| GET | `/accounts` | список своих счетов |
| POST | `/accounts/{id}/deposit` | пополнение |
| POST | `/accounts/{id}/withdraw` | списание |
| GET | `/accounts/{id}/cards` | карты счета (с расшифровкой) |
| POST | `/transfer` | перевод между счетами |
| POST | `/cards` | выпуск карты (номер, срок, CVV один раз) |
| POST | `/credits` | оформить кредит (аннуитет + график) |
| GET | `/credits/{creditId}/schedule` | график платежей по кредиту |
| GET | `/accounts/{accountId}/predict?days=N` | прогноз баланса (N<=365) |
| GET | `/analytics` | доходы/расходы за месяц + кредитная нагрузка |
| GET | `/cbr/rate` | текущая ставка ЦБ и эффективная ставка банка |

Денежные суммы в JSON - числа рублей с двумя знаками (`100000.50`), внутри - целые копейки
Каждый защищенный эндпоинт проверяет владение ресурсом (чужой счет/карта/кредит -> 403)

## Примеры запросов (curl)

```bash
# Регистрация и логин
curl -X POST localhost:8080/register -d '{"email":"a@b.io","username":"alice","password":"supersecret1"}'
TOKEN=$(curl -s -X POST localhost:8080/login -d '{"email":"a@b.io","password":"supersecret1"}' | jq -r .token)
AUTH="Authorization: Bearer $TOKEN"

# Счет, пополнение
curl -X POST localhost:8080/accounts -H "$AUTH"
curl -X POST localhost:8080/accounts/1/deposit -H "$AUTH" -d '{"amount":50000}'

# Кредит и график (тело зачисляется на счет)
curl -X POST localhost:8080/credits -H "$AUTH" -d '{"account_id":1,"principal":100000,"term_months":12}'
curl localhost:8080/credits/1/schedule -H "$AUTH"

# Аналитика, прогноз, ставка ЦБ
curl localhost:8080/analytics -H "$AUTH"
curl "localhost:8080/accounts/1/predict?days=60" -H "$AUTH"
curl localhost:8080/cbr/rate -H "$AUTH"
```

## Ручная проверка (сценарий)

Полный прогон всех функций из ТЗ

Используется `jq` – CLI-парсер JSON: вырезает нужное поле из ответа и кладёт в переменную
(например, токен после логина или id созданного счёта). Без него пришлось бы копировать
значения вручную из каждого ответа

Установка `jq`:

| OS | Команда |
|---|---|
| macOS | `brew install jq` |
| Ubuntu/Debian | `sudo apt install jq` |
| Windows | `winget install jqlang.jq` |

```bash
B=localhost:8080

# ── 1. Регистрация ────────────────────────────────────────────────────────────
curl -s -X POST $B/register -H "Content-Type: application/json" \
  -d '{"email":"alice@bank.io","username":"alice","password":"supersecret1"}'
# {"id":1,"email":"alice@bank.io","username":"alice","created_at":"..."}

# Дубль email → 409
curl -s -o /dev/null -w "%{http_code}\n" -X POST $B/register \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@bank.io","username":"alice2","password":"supersecret1"}'
# 409

# Невалидный email → 400
curl -s -o /dev/null -w "%{http_code}\n" -X POST $B/register \
  -H "Content-Type: application/json" \
  -d '{"email":"not-email","username":"x","password":"short"}'
# 400

# ── 2. Логин → токен ──────────────────────────────────────────────────────────
TOKEN=$(curl -s -X POST $B/login -H "Content-Type: application/json" \
  -d '{"email":"alice@bank.io","password":"supersecret1"}' | jq -r .token)
AUTH="Authorization: Bearer $TOKEN"

# Без токена → 401
curl -s -o /dev/null -w "%{http_code}\n" $B/accounts
# 401

# Битый токен → 401
curl -s -o /dev/null -w "%{http_code}\n" $B/accounts -H "Authorization: Bearer garbage"
# 401

# ── 3. Счета, пополнение, списание ───────────────────────────────────────────
ACC1=$(curl -s -X POST $B/accounts -H "$AUTH" | jq .id)
ACC2=$(curl -s -X POST $B/accounts -H "$AUTH" | jq .id)

# Пополнение → баланс 1000.50
curl -s -X POST $B/accounts/$ACC1/deposit -H "$AUTH" -H "Content-Type: application/json" \
  -d '{"amount":1000.50}' | jq .balance
# 1000.50

# Список счетов
curl -s $B/accounts -H "$AUTH" | jq '[.[] | {id, balance}]'

# ── 4. Переводы ───────────────────────────────────────────────────────────────
curl -s -X POST $B/transfer -H "$AUTH" -H "Content-Type: application/json" \
  -d "{\"from_account_id\":$ACC1,\"to_account_id\":$ACC2,\"amount\":250.25}"
# {"status":"completed","amount":250.25,...}

# Проверка балансов: 750.25 и 250.25
curl -s $B/accounts -H "$AUTH" | jq '[.[] | {id, balance}]'

# Перевод себе → 400
curl -s -o /dev/null -w "%{http_code}\n" -X POST $B/transfer \
  -H "$AUTH" -H "Content-Type: application/json" \
  -d "{\"from_account_id\":$ACC1,\"to_account_id\":$ACC1,\"amount\":10}"
# 400

# Недостаточно средств → 422
curl -s -o /dev/null -w "%{http_code}\n" -X POST $B/transfer \
  -H "$AUTH" -H "Content-Type: application/json" \
  -d "{\"from_account_id\":$ACC1,\"to_account_id\":$ACC2,\"amount\":9999}"
# 422

# Чужой счёт → 403 (подставить id счёта другого пользователя)
# curl -s -o /dev/null -w "%{http_code}\n" -X POST $B/accounts/1/deposit \
#   -H "$AUTH" -H "Content-Type: application/json" -d '{"amount":1}'
# 403

# ── 5. Карты ─────────────────────────────────────────────────────────────────
# Выпуск: номер (алгоритм Луна) + CVV один раз
curl -s -X POST $B/cards -H "$AUTH" -H "Content-Type: application/json" \
  -d "{\"account_id\":$ACC1}"
# {"number":"4226773807461175","expiry":"06/30","cvv":"921",...}

# Список карт: номер расшифрован, CVV отсутствует
curl -s $B/accounts/$ACC1/cards -H "$AUTH"
# [{"number":"4226773807461175","expiry":"06/30",...}]  — cvv поля нет

# ── 6. Кредит и график ───────────────────────────────────────────────────────
# Тело кредита зачисляется на счёт
CREDIT_ID=$(curl -s -X POST $B/credits -H "$AUTH" -H "Content-Type: application/json" \
  -d "{\"account_id\":$ACC1,\"principal\":100000,\"term_months\":12}" | jq .credit.id)

# Аннуитетный платёж ~9239.54 при ставке ЦБ + маржа 5%
curl -s $B/credits/$CREDIT_ID/schedule -H "$AUTH" | jq '[.[:2][] | {due_date,amount,paid}]'
# первые 2 платежа по 9239.54, paid: false

# ── 7. Аналитика и прогноз ───────────────────────────────────────────────────
curl -s $B/analytics -H "$AUTH" | jq '{income: .month.income, expense: .month.expense}'
curl -s "$B/accounts/$ACC1/predict?days=30" -H "$AUTH"
# {"current_balance":...,"scheduled_outflow":9239.54,"predicted_balance":...}

# Прогноз > 365 дней → 400
curl -s -o /dev/null -w "%{http_code}\n" "$B/accounts/$ACC1/predict?days=999" -H "$AUTH"
# 400

# ── 8. Ставка ЦБ РФ (SOAP) ───────────────────────────────────────────────────
curl -s $B/cbr/rate -H "$AUTH"
# {"key_rate":14.5,"effective_rate":19.5,"live":true}
```
## Пример логов по сценарию

Структурное JSON-логирование (logrus) в действии — прогон полного сценария проверки:

![Логи сервера](docs/logs.png)

Каждое событие содержит `level`, `msg`, `time` и контекстные поля (`user_id`, `account_id`)
Уровень настраивается через `LOG_LEVEL`
## Безопасность

- Пароли - bcrypt (соль внутри хеша), наружу `password_hash` не отдается (`json:"-"`)
- CVV - bcrypt-хеш; открытый CVV возвращается ровно один раз при выпуске карты
- Номер и срок карты - PGP-шифр (gopenpgp) Принцип fail-fast: без рабочих ключей сервис
  не стартует, при сбое шифрования возвращается ошибка (без тихого base64-фолбэка)
- HMAC-SHA256 номера карты - контроль целостности и поиск дублей без расшифровки;
  при чтении сверяется HMAC расшифрованного номера
- JWT (HS256, секрет из `JWT_SECRET`, срок 24ч) userID кладется в контекст запроса
  через middleware под неэкспортируемым типом ключа (защита от коллизий)
- Проверка прав: операции над чужими счетами/картами/кредитами отклоняются (403)
- Овердрафт исключен на уровне БД (`CHECK balance >= 0`) и в логике перевода

## Интеграции

- ЦБ РФ: SOAP 1.2 запрос `KeyRate` к `https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx`,
  ответ парсится через etree (`//diffgram/KeyRate/KR -> Rate`) К ключевой ставке добавляется
  маржа банка (`CBR_MARGIN`) При недоступности ЦБ берется `CBR_FALLBACK_RATE`, оформление
  кредита не блокируется (предупреждение в лог)
- SMTP: уведомления об успешном списании платежа отправляются асинхронно после commit
  (сбой почты не откатывает операцию) Без `SMTP_HOST` письма логируются как пропущенные

## Шедулер

Фоновая горутина (`platform/scheduler`) с тикером раз в 12 часов:

1. Выбирает непогашенные платежи со сроком <= сейчас
2. Под блокировкой счета (`SELECT FOR UPDATE`) списывает платеж, если средств достаточно:
   помечает платеж оплаченным, пишет транзакцию, закрывает кредит при полном погашении,
   отправляет email
3. При нехватке средств начисляет штраф +10% к сумме платежа (разово, чтобы не накапливать)

Горутина завершается по отмене контекста (graceful shutdown), `ticker.Stop()` исключает утечку

## Схема базы данных

Шесть таблиц (`migrations/0001_init.sql`), деньги - `NUMERIC(18,2)`:

- `users` - id, email (UNIQUE), username (UNIQUE), password_hash, created_at
- `accounts` - id, user_id (FK), balance (CHECK >= 0), currency (RUB), created_at
- `cards` - id, account_id (FK), number_pgp, expiry_pgp, cvv_bcrypt, number_hmac (UNIQUE), created_at
- `transactions` - id, from_account_id, to_account_id (nullable FK), amount, type, status, description, created_at
- `credits` - id, account_id (FK), principal, rate, term_months, monthly_payment, status, created_at
- `payment_schedules` - id, credit_id (FK), due_date, amount, principal_part, interest_part, penalty, paid, created_at

## Тестирование

```bash
make test     # все тесты
make race     # тесты под детектором гонок (go test -race)
make vet      # go vet
make tools    # установить форматтеры gofumpt + goimports (один раз)
make fmt      # форматирование: gofumpt (строже gofmt) + goimports
```

Покрыта детерминированная доменная логика: алгоритм Луна (валидность + 1000 генераций
проходят проверку), аннуитет (нулевая ставка = равные доли тела; эталон 8884.88 для
100000 под 12% на 12 месяцев), консистентность графика (сумма тел погашения точно равна
основному долгу, последний платеж добивает копеечный остаток) Конкурентные места
(переводы, шедулер) защищены транзакцией с блокировкой строк в порядке возрастания id

## Соответствие ТЗ

| Слой | Баллы | Где реализовано |
|---|---|---|
| Модели (структуры, JSON, валидация, уникальность) | 6 | `core/domain/*`, теги validator |
| Репозитории (SQL, параметризация, ошибки, транзакции) | 6 | `adapter/postgres/*` |
| Сервисы (auth, счета, переводы, Луна, аннуитет, SMTP, SOAP, шедулер, logrus) | 14 | `core/service/*`, `adapter/{cbr,smtp}`, `platform/{scheduler,logger}` |
| Обработчики (валидация, JSON, вызов сервисов, все эндпоинты, права) | 8 | `transport/http/handlers_*` |
| Маршрутизация (публичные + защищенные) | 4 | `transport/http/router.go` |
| Middleware (JWT, блокировка, userID в контекст) | 4 | `transport/http/middleware.go` |
| Безопасность (bcrypt пароли, PGP+HMAC, bcrypt CVV, права) | 6 | `adapter/crypto/*`, сервисы |
| База данных (таблицы) | 2 | `migrations/0001_init.sql` |
| Итого | 50 | |
