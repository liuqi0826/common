package database

import (
	"context"
	"database/sql"
)

// ScanRow 执行 QueryRow 并 Scan 到 dest。
func ScanRow(ctx context.Context, db SQLDB, query string, dest []any, args ...any) error {
	if db == nil {
		return ErrNotConnected
	}
	if ctx == nil {
		ctx = context.Background()
	}
	row, err := db.QueryRowContext(ctx, query, args...)
	if err != nil {
		return err
	}
	return row.Scan(dest...)
}

// Exists 判断查询是否至少返回一行。
func Exists(ctx context.Context, db SQLDB, query string, args ...any) (bool, error) {
	if db == nil {
		return false, ErrNotConnected
	}
	if ctx == nil {
		ctx = context.Background()
	}
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	return rows.Next(), rows.Err()
}

// Count 执行返回单列计数的查询（如 SELECT COUNT(*) ...）。
func Count(ctx context.Context, db SQLDB, query string, args ...any) (int64, error) {
	var n int64
	if err := ScanRow(ctx, db, query, []any{&n}, args...); err != nil {
		return 0, err
	}
	return n, nil
}

// ForEachRow 遍历查询结果；fn 返回错误则中止。
func ForEachRow(ctx context.Context, db SQLDB, query string, args []any, fn func(rows *sql.Rows) error) error {
	if db == nil {
		return ErrNotConnected
	}
	if ctx == nil {
		ctx = context.Background()
	}
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := fn(rows); err != nil {
			return err
		}
	}
	return rows.Err()
}

// ExecScripts 按顺序执行多条 SQL（非事务）；任一步失败即返回。
func ExecScripts(ctx context.Context, db SQLDB, scripts ...string) error {
	if db == nil {
		return ErrNotConnected
	}
	if ctx == nil {
		ctx = context.Background()
	}
	for _, s := range scripts {
		if s == "" {
			continue
		}
		if _, err := db.ExecContext(ctx, s); err != nil {
			return err
		}
	}
	return nil
}
