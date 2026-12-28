package database

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"time"

	"github.com/liuqi0826/common/utils"
)

// Migration 一条 SQL 迁移。
type Migration struct {
	Version int
	Name    string
	Up      string
	Down    string // 可选；RollbackLast 时使用
}

const schemaMigrationsTable = `_schema_migrations`

func ensureMigrationsTable(ctx context.Context, db SQLDB) error {
	// SQLite / Postgres 允许 TEXT 列带 DEFAULT ''。
	// MySQL 8 严格模式不允许 BLOB/TEXT 列设置默认值，因此改用 VARCHAR。
	ddl := `
CREATE TABLE IF NOT EXISTS `+schemaMigrationsTable+` (
  version INTEGER PRIMARY KEY,
  name TEXT NOT NULL DEFAULT '',
  applied_at TEXT NOT NULL DEFAULT ''
)`
	if db.Driver() == DriverMySQL {
		ddl = `
CREATE TABLE IF NOT EXISTS `+schemaMigrationsTable+` (
  version INT PRIMARY KEY,
  name VARCHAR(255) NOT NULL DEFAULT '',
  applied_at VARCHAR(64) NOT NULL DEFAULT ''
)`
	}
	_, err := db.ExecContext(ctx, ddl)
	return err
}

func appliedVersions(ctx context.Context, db SQLDB) (map[int]bool, error) {
	rows, err := db.QueryContext(ctx, `SELECT version FROM `+schemaMigrationsTable)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int]bool)
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out[v] = true
	}
	return out, rows.Err()
}

// Migrate 按 Version 升序应用尚未执行的 Up 脚本。
func Migrate(ctx context.Context, db SQLDB, migrations []Migration) error {
	if db == nil {
		return ErrNotConnected
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ensureMigrationsTable(ctx, db); err != nil {
		return utils.Wrap(err, "ensure migrations table")
	}
	applied, err := appliedVersions(ctx, db)
	if err != nil {
		return utils.Wrap(err, "list migrations")
	}
	list := append([]Migration(nil), migrations...)
	sort.Slice(list, func(i, j int) bool { return list[i].Version < list[j].Version })

	for _, m := range list {
		if m.Version <= 0 {
			return fmt.Errorf("%w: migration version must be > 0", ErrInvalidArgument)
		}
		if applied[m.Version] {
			continue
		}
		if m.Up == "" {
			return fmt.Errorf("%w: migration %d empty Up", ErrInvalidArgument, m.Version)
		}
		appliedAt := time.Now().UTC().Format(time.RFC3339)
		err := db.InTx(ctx, nil, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, m.Up); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx,
				`INSERT INTO `+schemaMigrationsTable+`(version, name, applied_at) VALUES(?,?,?)`,
				m.Version, m.Name, appliedAt,
			)
			return err
		})
		if err != nil {
			return utils.Wrapf(err, "migrate %d %s", m.Version, m.Name)
		}
	}
	return nil
}

// CurrentVersion 返回已应用的最大版本；无记录返回 0。
func CurrentVersion(ctx context.Context, db SQLDB) (int, error) {
	if db == nil {
		return 0, ErrNotConnected
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ensureMigrationsTable(ctx, db); err != nil {
		return 0, err
	}
	var v sql.NullInt64
	row, err := db.QueryRowContext(ctx, `SELECT MAX(version) FROM `+schemaMigrationsTable)
	if err != nil {
		return 0, err
	}
	if err := row.Scan(&v); err != nil {
		return 0, err
	}
	if !v.Valid {
		return 0, nil
	}
	return int(v.Int64), nil
}

// RollbackLast 回滚最近一条有 Down 脚本的迁移。
func RollbackLast(ctx context.Context, db SQLDB, migrations []Migration) error {
	if db == nil {
		return ErrNotConnected
	}
	if ctx == nil {
		ctx = context.Background()
	}
	cur, err := CurrentVersion(ctx, db)
	if err != nil {
		return err
	}
	if cur == 0 {
		return nil
	}
	var target *Migration
	for i := range migrations {
		if migrations[i].Version == cur {
			target = &migrations[i]
			break
		}
	}
	if target == nil {
		return fmt.Errorf("%w: migration version %d not found in list", ErrNotFound, cur)
	}
	if target.Down == "" {
		return fmt.Errorf("%w: migration %d has no Down", ErrUnsupported, cur)
	}
	return db.InTx(ctx, nil, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, target.Down); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM `+schemaMigrationsTable+` WHERE version=?`, cur)
		return err
	})
}
