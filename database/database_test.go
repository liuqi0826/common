package database

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSQLiteCRUDAndTx(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenSQL(DriverSQLite, filepath.Join(dir, "t.db"), SQLOptions{
		PingInterval: 0,
		MaxOpenConns: 5,
		MaxIdleConns: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if !db.Connected() {
		t.Fatal("expected connected")
	}
	_, err = db.Exec(`CREATE TABLE item (id INTEGER PRIMARY KEY, name TEXT)`)
	if err != nil {
		t.Fatal(err)
	}
	err = db.InTx(context.Background(), nil, func(tx *sql.Tx) error {
		_, e := tx.Exec(`INSERT INTO item(name) VALUES(?)`, "a")
		return e
	})
	if err != nil {
		t.Fatal(err)
	}
	row, err := db.QueryRow(`SELECT name FROM item WHERE id=1`)
	if err != nil {
		t.Fatal(err)
	}
	var name string
	if err := row.Scan(&name); err != nil || name != "a" {
		t.Fatalf("scan: %v %q", err, name)
	}
}

func TestSQLNotConnected(t *testing.T) {
	var p SQLProxy
	if _, err := p.Exec("SELECT 1"); err != ErrNotConnected {
		t.Fatalf("got %v", err)
	}
}

func TestLevelDBCache(t *testing.T) {
	dir := t.TempDir()
	c, err := OpenLevelDB(filepath.Join(dir, "lv"))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if err := c.Set("k", "v", 0); err != nil {
		t.Fatal(err)
	}
	got, err := c.Get("k")
	if err != nil || got != "v" {
		t.Fatalf("get: %v %q", err, got)
	}
	if _, err := c.Get("missing"); err != ErrNotFound {
		t.Fatalf("missing: %v", err)
	}
	if err := c.Del("k"); err != nil {
		t.Fatal(err)
	}
}

func TestMySQLDSN(t *testing.T) {
	dsn := MySQLDSN("127.0.0.1:3306", "u", "p", "db", "")
	for _, part := range []string{"u:p@tcp(127.0.0.1:3306)/db", "charset=utf8mb4", "parseTime=true"} {
		if !strings.Contains(dsn, part) {
			t.Fatalf("dsn missing %q: %q", part, dsn)
		}
	}
}

func TestPostgresDSN(t *testing.T) {
	dsn := PostgresDSN("127.0.0.1", "u", "p", "db", "")
	for _, part := range []string{"postgres://", "u:", "@127.0.0.1:5432/db", "sslmode=disable"} {
		if !strings.Contains(dsn, part) {
			t.Fatalf("dsn missing %q: %q", part, dsn)
		}
	}
	if DriverPostgres != "pgx" {
		t.Fatalf("driver=%q", DriverPostgres)
	}
}

func TestSQLCloseStopsHealth(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenSQL(DriverSQLite, filepath.Join(dir, "h.db"), SQLOptions{
		PingInterval: 20 * time.Millisecond,
		MaxOpenConns: 2,
		MaxIdleConns: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if db.Connected() {
		t.Fatal("should be disconnected")
	}
}

func TestMemoryKV(t *testing.T) {
	var store KVStore
	store = &MemoryKV{}
	store.(*MemoryKV).Constructor()
	defer store.Close()

	if err := store.Set("a", "1", 0); err != nil {
		t.Fatal(err)
	}
	v, err := store.Get("a")
	if err != nil || v != "1" {
		t.Fatalf("%v %q", err, v)
	}
	if err := store.Set("b", "2", 30*time.Millisecond); err != nil {
		t.Fatal(err)
	}
	time.Sleep(50 * time.Millisecond)
	if _, err := store.Get("b"); err != ErrNotFound {
		t.Fatalf("ttl: %v", err)
	}
	if store.Backend() != "memory" {
		t.Fatal(store.Backend())
	}
}

func TestSQLDBInterface(t *testing.T) {
	dir := t.TempDir()
	var db SQLDB
	var err error
	db, err = OpenSQL(DriverSQLite, filepath.Join(dir, "iface.db"), SQLOptions{PingInterval: 0, MaxOpenConns: 2, MaxIdleConns: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TABLE t(x INT)`); err != nil {
		t.Fatal(err)
	}
}

func TestSQLReconnect(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "re.db")
	db, err := OpenSQL(DriverSQLite, path, SQLOptions{
		PingInterval:  0,
		AutoReconnect: true,
		MaxOpenConns:  2,
		MaxIdleConns:  1,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := db.Reconnect(); err != nil {
		t.Fatal(err)
	}
	if !db.Connected() {
		t.Fatal("expected connected after reconnect")
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS t(x INT)`); err != nil {
		t.Fatal(err)
	}
}
