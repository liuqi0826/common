package database

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

func TestScanHelpers(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenSQL(DriverSQLite, filepath.Join(dir, "scan.db"), SQLOptions{PingInterval: 0, MaxOpenConns: 2, MaxIdleConns: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE item(id INTEGER PRIMARY KEY, name TEXT)`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO item(name) VALUES('a'),('b')`)
	if err != nil {
		t.Fatal(err)
	}

	var name string
	if err := ScanRow(context.Background(), db, `SELECT name FROM item WHERE id=?`, []any{&name}, 1); err != nil || name != "a" {
		t.Fatalf("%v %q", err, name)
	}
	n, err := Count(context.Background(), db, `SELECT COUNT(*) FROM item`)
	if err != nil || n != 2 {
		t.Fatalf("count=%d err=%v", n, err)
	}
	ok, err := Exists(context.Background(), db, `SELECT 1 FROM item WHERE name=?`, "b")
	if err != nil || !ok {
		t.Fatalf("exists: %v %v", ok, err)
	}
	var names []string
	err = ForEachRow(context.Background(), db, `SELECT name FROM item ORDER BY id`, nil, func(rows *sql.Rows) error {
		var s string
		if e := rows.Scan(&s); e != nil {
			return e
		}
		names = append(names, s)
		return nil
	})
	if err != nil || len(names) != 2 || names[0] != "a" {
		t.Fatalf("%v %#v", err, names)
	}
}

func TestMemoryKVBatch(t *testing.T) {
	mem := &MemoryKV{}
	mem.Constructor()
	var store KVBatch = mem
	defer store.Close()

	if err := store.MSet(map[string]string{"a": "1", "b": "2"}, 0); err != nil {
		t.Fatal(err)
	}
	got, err := store.MGet([]string{"a", "b", "c"})
	if err != nil {
		t.Fatal(err)
	}
	if got["a"] != "1" || got["b"] != "2" || len(got) != 2 {
		t.Fatalf("%#v", got)
	}
	if err := store.MDel([]string{"a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Get("a"); err != ErrNotFound {
		t.Fatal(err)
	}
}

func TestLevelDBBatch(t *testing.T) {
	dir := t.TempDir()
	c, err := OpenLevelDB(filepath.Join(dir, "batch"))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	if err := c.MSet(map[string]string{"k1": "v1", "k2": "v2"}, 0); err != nil {
		t.Fatal(err)
	}
	got, err := c.MGet([]string{"k1", "k2", "k3"})
	if err != nil || got["k1"] != "v1" || got["k2"] != "v2" || len(got) != 2 {
		t.Fatalf("%v %#v", err, got)
	}
	if err := c.MDel([]string{"k1", "k2"}); err != nil {
		t.Fatal(err)
	}
}

func TestMigrateAndRollback(t *testing.T) {
	dir := t.TempDir()
	db, err := OpenSQL(DriverSQLite, filepath.Join(dir, "mig.db"), SQLOptions{PingInterval: 0, MaxOpenConns: 2, MaxIdleConns: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	ms := []Migration{
		{Version: 1, Name: "init", Up: `CREATE TABLE t(id INTEGER PRIMARY KEY)`, Down: `DROP TABLE t`},
		{Version: 2, Name: "col", Up: `ALTER TABLE t ADD COLUMN name TEXT`, Down: ``},
	}
	if err := Migrate(context.Background(), db, ms); err != nil {
		t.Fatal(err)
	}
	v, err := CurrentVersion(context.Background(), db)
	if err != nil || v != 2 {
		t.Fatalf("version=%d err=%v", v, err)
	}
	// 再跑一次应幂等
	if err := Migrate(context.Background(), db, ms); err != nil {
		t.Fatal(err)
	}
	// v2 无 Down，RollbackLast 应失败
	if err := RollbackLast(context.Background(), db, ms); err == nil {
		t.Fatal("expected rollback error for empty Down")
	}
	// 只保留 v1 可回滚
	ms1 := []Migration{ms[0]}
	// 手动把版本回退测试：应用仅含 down 的场景
	db2, err := OpenSQL(DriverSQLite, filepath.Join(dir, "mig2.db"), SQLOptions{PingInterval: 0, MaxOpenConns: 2, MaxIdleConns: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	if err := Migrate(context.Background(), db2, ms1); err != nil {
		t.Fatal(err)
	}
	if err := RollbackLast(context.Background(), db2, ms1); err != nil {
		t.Fatal(err)
	}
	v, err = CurrentVersion(context.Background(), db2)
	if err != nil || v != 0 {
		t.Fatalf("after rollback version=%d err=%v", v, err)
	}
	_ = time.Second
}
