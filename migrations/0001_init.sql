-- Начальная схема банковского сервиса go-n-go-bank.
-- Деньги хранятся как NUMERIC(18,2) (рубли с копейками), в коде - целые копейки int64.
-- Файл монтируется в /docker-entrypoint-initdb.d и применяется PostgreSQL автоматически
-- при первой инициализации тома. Повторный накат вручную: psql "$DB_DSN" -f 0001_init.sql.

BEGIN;

-- pgcrypto: доступны gen_random_uuid(), digest() и пр. (требование ТЗ).
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Пользователи. email и username уникальны (проверка уникальности на уровне БД).
CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL PRIMARY KEY,
    email         TEXT        NOT NULL UNIQUE,
    username      TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Счета. Баланс не может уйти в минус (страховка на уровне БД против овердрафта).
CREATE TABLE IF NOT EXISTS accounts (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    balance    NUMERIC(18, 2) NOT NULL DEFAULT 0 CHECK (balance >= 0),
    currency   TEXT          NOT NULL DEFAULT 'RUB' CHECK (currency = 'RUB'),
    created_at TIMESTAMPTZ   NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_accounts_user_id ON accounts (user_id);

-- Карты. Номер и срок - PGP-шифр (TEXT armored), CVV - bcrypt-хеш,
-- number_hmac - HMAC-SHA256 номера для контроля целостности и поиска без расшифровки.
CREATE TABLE IF NOT EXISTS cards (
    id          BIGSERIAL PRIMARY KEY,
    account_id  BIGINT      NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    number_pgp  TEXT        NOT NULL,
    expiry_pgp  TEXT        NOT NULL,
    cvv_bcrypt  TEXT        NOT NULL,
    number_hmac TEXT        NOT NULL UNIQUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_cards_account_id ON cards (account_id);

-- История операций. from/to nullable: пополнение - только to, списание - только from.
CREATE TABLE IF NOT EXISTS transactions (
    id              BIGSERIAL PRIMARY KEY,
    from_account_id BIGINT      REFERENCES accounts (id) ON DELETE SET NULL,
    to_account_id   BIGINT      REFERENCES accounts (id) ON DELETE SET NULL,
    amount          NUMERIC(18, 2) NOT NULL CHECK (amount > 0),
    type            TEXT        NOT NULL,
    status          TEXT        NOT NULL DEFAULT 'completed',
    description     TEXT        NOT NULL DEFAULT '',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_tx_from ON transactions (from_account_id);
CREATE INDEX IF NOT EXISTS idx_tx_to ON transactions (to_account_id);
CREATE INDEX IF NOT EXISTS idx_tx_created_at ON transactions (created_at);

-- Кредиты. rate - годовая ставка в процентах (ставка ЦБ + маржа банка).
CREATE TABLE IF NOT EXISTS credits (
    id              BIGSERIAL PRIMARY KEY,
    account_id      BIGINT        NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    principal       NUMERIC(18, 2) NOT NULL CHECK (principal > 0),
    rate            NUMERIC(6, 2)  NOT NULL CHECK (rate >= 0),
    term_months     INT           NOT NULL CHECK (term_months > 0),
    monthly_payment NUMERIC(18, 2) NOT NULL CHECK (monthly_payment >= 0),
    status          TEXT          NOT NULL DEFAULT 'active',
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_credits_account_id ON credits (account_id);

-- График платежей по кредиту. paid - погашен ли платёж, penalty - накопленный штраф.
CREATE TABLE IF NOT EXISTS payment_schedules (
    id             BIGSERIAL PRIMARY KEY,
    credit_id      BIGINT      NOT NULL REFERENCES credits (id) ON DELETE CASCADE,
    due_date       DATE        NOT NULL,
    amount         NUMERIC(18, 2) NOT NULL CHECK (amount >= 0),
    principal_part NUMERIC(18, 2) NOT NULL DEFAULT 0,
    interest_part  NUMERIC(18, 2) NOT NULL DEFAULT 0,
    penalty        NUMERIC(18, 2) NOT NULL DEFAULT 0,
    paid           BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_schedule_credit_id ON payment_schedules (credit_id);
CREATE INDEX IF NOT EXISTS idx_schedule_due ON payment_schedules (due_date) WHERE paid = FALSE;

COMMIT;
