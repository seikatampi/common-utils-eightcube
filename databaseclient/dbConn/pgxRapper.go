package databaseClient

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PgxPoolIface defines the subset of pgxpool.Pool methods that our repository needs.
type PgxPoolIface interface {
	Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row
	Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error)
	Acquire(ctx context.Context) (*pgxpool.Conn, error)
	AcquireAllIdle(ctx context.Context) []*pgxpool.Conn
	AcquireFunc(ctx context.Context, f func(*pgxpool.Conn) error) error
	Begin(ctx context.Context) (pgx.Tx, error)
	BeginTx(ctx context.Context, txOptions pgx.TxOptions) (pgx.Tx, error)
	Ping(ctx context.Context) error
	Close()
	Stat() *pgxpool.Stat
	Config() *pgxpool.Config
	Reset()
	CopyFrom(ctx context.Context, tableName pgx.Identifier, columnNames []string, rowSrc pgx.CopyFromSource) (int64, error)
	SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults
}

// PgxPoolWrapper wraps a *pgxpool.Pool to implement PgxPoolIface.
type PgxPoolWrapper struct {
	*pgxpool.Pool
}

// Query wraps the Query method of *pgxpool.Pool.
func (p *PgxPoolWrapper) Query(ctx context.Context, sql string, args ...interface{}) (pgx.Rows, error) {
	return p.Pool.Query(ctx, sql, args...)
}

// QueryRow wraps the QueryRow method of *pgxpool.Pool.
func (p *PgxPoolWrapper) QueryRow(ctx context.Context, sql string, args ...interface{}) pgx.Row {
	return p.Pool.QueryRow(ctx, sql, args...)
}

// Exec wraps the Exec method of *pgxpool.Pool.
func (p *PgxPoolWrapper) Exec(ctx context.Context, sql string, args ...interface{}) (pgconn.CommandTag, error) {
	return p.Pool.Exec(ctx, sql, args...)
}

// Acquire wraps the Acquire method of *pgxpool.Pool.
func (p *PgxPoolWrapper) Acquire(ctx context.Context) (*pgxpool.Conn, error) {
	return p.Pool.Acquire(ctx)
}

// AcquireAllIdle wraps the AcquireAllIdle method of *pgxpool.Pool.
func (p *PgxPoolWrapper) AcquireAllIdle(ctx context.Context) []*pgxpool.Conn {
	return p.Pool.AcquireAllIdle(ctx)
}

// AcquireFunc wraps the AcquireFunc method of *pgxpool.Pool.
func (p *PgxPoolWrapper) AcquireFunc(ctx context.Context, f func(*pgxpool.Conn) error) error {
	return p.Pool.AcquireFunc(ctx, f)
}

// Begin wraps the Begin method of *pgxpool.Pool.
func (p *PgxPoolWrapper) Begin(ctx context.Context) (pgx.Tx, error) {
	return p.Pool.Begin(ctx)
}

// BeginTx wraps the BeginTx method of *pgxpool.Pool.
func (p *PgxPoolWrapper) BeginTx(ctx context.Context, txOptions pgx.TxOptions) (pgx.Tx, error) {
	return p.Pool.BeginTx(ctx, txOptions)
}

// Ping wraps the Ping method of *pgxpool.Pool.
func (p *PgxPoolWrapper) Ping(ctx context.Context) error {
	return p.Pool.Ping(ctx)
}

// Close wraps the Close method of *pgxpool.Pool.
func (p *PgxPoolWrapper) Close() {
	p.Pool.Close()
}

// Stat wraps the Stat method of *pgxpool.Pool.
func (p *PgxPoolWrapper) Stat() *pgxpool.Stat {
	return p.Pool.Stat()
}

// Config wraps the Config method of *pgxpool.Pool.
func (p *PgxPoolWrapper) Config() *pgxpool.Config {
	return p.Pool.Config()
}

// Reset can be used to reset the pool's statistics.
func (p *PgxPoolWrapper) Reset() {
	p.Pool.Reset()
}

// CopyFrom wraps the CopyFrom method of *pgxpool.Pool.
func (p *PgxPoolWrapper) CopyFrom(ctx context.Context, tableName pgx.Identifier, columnNames []string, rowSrc pgx.CopyFromSource) (int64, error) {
	return p.Pool.CopyFrom(ctx, tableName, columnNames, rowSrc)
}

// SendBatch wraps the SendBatch method of *pgxpool.Pool.
func (p *PgxPoolWrapper) SendBatch(ctx context.Context, b *pgx.Batch) pgx.BatchResults {
	return p.Pool.SendBatch(ctx, b)
}
