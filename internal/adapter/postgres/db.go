// Package postgres - адаптер хранилища на database/sql + lib/pq. Реализует порты
// репозиториев. Запросы параметризованы ($1, $2 - канон PostgreSQL, защита от инъекций).
// Деньги в БД - NUMERIC(18,2); на границе репозитория конвертируются в копейки int64.
package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq" // драйвер postgres, регистрируется через init()

	"go-n-go-bank/internal/core/domain"
)

// sql.Open не гарантирует соединение; Ping проверяет доступность.
func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("sql.Open: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		return nil, fmt.Errorf("ping БД: %w", err)
	}
	return db, nil
}

// querier - общий контракт *sql.DB и *sql.Tx. Репозитории работают через него,
// получая транзакцию из контекста, если она есть (см. TxManager).
type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// ctxTxKey - неэкспортируемый тип ключа для защиты от коллизий в контексте.
type ctxTxKey struct{}

func txFromCtx(ctx context.Context) (*sql.Tx, bool) {
	tx, ok := ctx.Value(ctxTxKey{}).(*sql.Tx)
	return tx, ok
}

// Форматирует в NUMERIC: рубли с точкой (18.99).
func moneyParam(m domain.Money) string { return m.RublesString() }

// NUMERIC * 100 → bigint: точная арифметика без потерь
func copecksExpr(col string) string { return "(" + col + " * 100)::bigint" }
