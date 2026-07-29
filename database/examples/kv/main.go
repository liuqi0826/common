package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/liuqi0826/common/database"
)

// 演示 Memory / LevelDB：单键与 KVBatch（MGet/MSet/MDel）。
func main() {
	fmt.Println("=== MemoryKV ===")
	memKV := &database.MemoryKV{}
	memKV.Constructor()
	var mem database.KVBatch = memKV
	defer mem.Close()

	if err := mem.Set("hello", "world", 0); err != nil {
		log.Fatal(err)
	}
	v, err := mem.Get("hello")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("get:", v)

	if err := mem.Set("temp", "x", 40*time.Millisecond); err != nil {
		log.Fatal(err)
	}
	time.Sleep(60 * time.Millisecond)
	if _, err := mem.Get("temp"); err != database.ErrNotFound {
		log.Fatalf("expected ErrNotFound after ttl, got %v", err)
	}
	fmt.Println("ttl expired ok")

	if err := mem.MSet(map[string]string{"a": "1", "b": "2", "c": "3"}, 0); err != nil {
		log.Fatal(err)
	}
	got, err := mem.MGet([]string{"a", "b", "missing"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("mget: %v\n", got)
	if err := mem.MDel([]string{"a", "c"}); err != nil {
		log.Fatal(err)
	}
	got, err = mem.MGet([]string{"a", "b", "c"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("after mdel: %v\n", got)

	dir, err := os.MkdirTemp("", "common-db-level-*")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)

	fmt.Println("=== LevelDB ===")
	lv, err := database.OpenLevelDB(filepath.Join(dir, "data"))
	if err != nil {
		log.Fatal(err)
	}
	defer lv.Close()

	if err := lv.MSet(map[string]string{"k1": "v1", "k2": "v2"}, 0); err != nil {
		log.Fatal(err)
	}
	got, err = lv.MGet([]string{"k1", "k2", "k3"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("leveldb mget: %v\n", got)
	if err := lv.Del("k1"); err != nil {
		log.Fatal(err)
	}
	if _, err := lv.Get("k1"); err != database.ErrNotFound {
		log.Fatalf("expected missing k1: %v", err)
	}
	fmt.Println("leveldb ok")
}
