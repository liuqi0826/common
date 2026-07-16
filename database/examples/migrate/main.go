package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/liuqi0826/common/database"
)

// 演示 Migrate / CurrentVersion / RollbackLast。
func main() {
	dir, err := os.MkdirTemp("", "common-db-migrate-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	db, err := database.OpenSQL(database.DriverSQLite, filepath.Join(dir, "mig.db"), database.SQLOptions{
		PingInterval: 0,
		MaxOpenConns: 2,
		MaxIdleConns: 1,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx := context.Background()
	migrations := []database.Migration{
		{
			Version: 1,
			Name:    "create_users",
			Up:      `CREATE TABLE users (id INTEGER PRIMARY KEY, email TEXT NOT NULL UNIQUE)`,
			Down:    `DROP TABLE users`,
		},
		{
			Version: 2,
			Name:    "create_notes",
			Up:      `CREATE TABLE notes (id INTEGER PRIMARY KEY, user_id INTEGER NOT NULL, body TEXT NOT NULL)`,
			Down:    `DROP TABLE notes`,
		},
	}

	if err := database.Migrate(ctx, db, migrations); err != nil {
		log.Fatal(err)
	}
	ver, err := database.CurrentVersion(ctx, db)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("after migrate, version:", ver)

	if _, err := db.ExecContext(ctx, `INSERT INTO users(email) VALUES(?)`, "a@example.com"); err != nil {
		log.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO notes(user_id, body) VALUES(?,?)`, 1, "hello"); err != nil {
		log.Fatal(err)
	}
	var email, body string
	if err := database.ScanRow(ctx, db, `SELECT email FROM users WHERE id=1`, []any{&email}); err != nil {
		log.Fatal(err)
	}
	if err := database.ScanRow(ctx, db, `SELECT body FROM notes WHERE id=1`, []any{&body}); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("user=%s note=%q\n", email, body)

	if err := database.RollbackLast(ctx, db, migrations); err != nil {
		log.Fatal(err)
	}
	ver, err = database.CurrentVersion(ctx, db)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("after rollback notes, version:", ver)

	ok, err := database.Exists(ctx, db, `SELECT 1 FROM sqlite_master WHERE type='table' AND name='notes'`)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("notes table exists:", ok)

	if err := database.Migrate(ctx, db, migrations); err != nil {
		log.Fatal(err)
	}
	ver, err = database.CurrentVersion(ctx, db)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("re-migrate, version:", ver)
	fmt.Println("migrate ok")
}
