package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/liuqi0826/common/database"
)

// 演示 SQLite：打开连接、事务、Scan/Count/Exists/ForEachRow。
func main() {
	dir, err := os.MkdirTemp("", "common-db-sqlite-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "demo.db")
	db, err := database.OpenSQL(database.DriverSQLite, path, database.SQLOptions{
		PingInterval: 0,
		MaxOpenConns: 5,
		MaxIdleConns: 2,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()
	_, err = db.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS item (
  id   INTEGER PRIMARY KEY,
  name TEXT NOT NULL,
  qty  INTEGER NOT NULL DEFAULT 0
)`)
	if err != nil {
		log.Fatal(err)
	}

	err = db.InTx(ctx, nil, func(tx *sql.Tx) error {
		if _, e := tx.ExecContext(ctx, `DELETE FROM item`); e != nil {
			return e
		}
		for _, row := range []struct {
			name string
			qty  int
		}{
			{"apple", 3},
			{"banana", 5},
			{"cherry", 2},
		} {
			if _, e := tx.ExecContext(ctx, `INSERT INTO item(name, qty) VALUES(?,?)`, row.name, row.qty); e != nil {
				return e
			}
		}
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	var name string
	var qty int
	if err := database.ScanRow(ctx, db, `SELECT name, qty FROM item WHERE id=?`, []any{&name, &qty}, 1); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("scan row #1: %s x%d\n", name, qty)

	n, err := database.Count(ctx, db, `SELECT COUNT(*) FROM item`)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("count:", n)

	ok, err := database.Exists(ctx, db, `SELECT 1 FROM item WHERE name=?`, "banana")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("exists banana:", ok)

	fmt.Println("items:")
	err = database.ForEachRow(ctx, db, `SELECT name, qty FROM item ORDER BY id`, nil, func(rows *sql.Rows) error {
		var n string
		var q int
		if e := rows.Scan(&n, &q); e != nil {
			return e
		}
		fmt.Printf("  - %s: %d\n", n, q)
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("sqlite ok:", path)
}
