package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/liuqi0826/common/database"
	"github.com/redis/go-redis/v9"
)

// 演示可选的 MySQL / PostgreSQL / Redis。
// 未设置对应环境变量时跳过该后端（本地无服务也能跑通）。
//
//	MYSQL_HOST=127.0.0.1:3306 MYSQL_USER=root MYSQL_PASS=... MYSQL_DB=test
//	POSTGRES_HOST=127.0.0.1:5432 POSTGRES_USER=postgres POSTGRES_PASS=... POSTGRES_DB=postgres
//	REDIS_ADDR=127.0.0.1:6379 REDIS_PASS= REDIS_DB=0
func main() {
	tryMySQL()
	tryPostgres()
	tryRedis()
}

func tryMySQL() {
	host := os.Getenv("MYSQL_HOST")
	if host == "" {
		fmt.Println("mysql: skipped (set MYSQL_HOST to enable)")
		return
	}
	dsn := database.MySQLDSN(
		host,
		envOr("MYSQL_USER", "root"),
		os.Getenv("MYSQL_PASS"),
		envOr("MYSQL_DB", "test"),
		"",
	)
	db, err := database.OpenSQL(database.DriverMySQL, dsn, database.SQLOptions{
		PingInterval: 0,
		MaxOpenConns: 5,
		MaxIdleConns: 2,
	})
	if err != nil {
		fmt.Println("mysql:", err)
		return
	}
	defer db.Close()

	ctx := context.Background()
	if err := db.PingContext(ctx); err != nil {
		fmt.Println("mysql ping:", err)
		return
	}
	var one int
	if err := database.ScanRow(ctx, db, `SELECT 1`, []any{&one}); err != nil {
		fmt.Println("mysql query:", err)
		return
	}
	fmt.Println("mysql ok, select 1 =>", one)
}

func tryPostgres() {
	host := os.Getenv("POSTGRES_HOST")
	if host == "" {
		fmt.Println("postgres: skipped (set POSTGRES_HOST to enable)")
		return
	}
	dsn := database.PostgresDSN(
		host,
		envOr("POSTGRES_USER", "postgres"),
		os.Getenv("POSTGRES_PASS"),
		envOr("POSTGRES_DB", "postgres"),
		envOr("POSTGRES_SSLMODE", "disable"),
	)
	db, err := database.OpenSQL(database.DriverPostgres, dsn, database.SQLOptions{
		PingInterval: 0,
		MaxOpenConns: 5,
		MaxIdleConns: 2,
	})
	if err != nil {
		fmt.Println("postgres:", err)
		return
	}
	defer db.Close()

	ctx := context.Background()
	if err := db.PingContext(ctx); err != nil {
		fmt.Println("postgres ping:", err)
		return
	}
	var v int
	if err := database.ScanRow(ctx, db, `SELECT 1`, []any{&v}); err != nil {
		fmt.Println("postgres query:", err)
		return
	}
	fmt.Println("postgres ok, select 1 =>", v)
}

func tryRedis() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		fmt.Println("redis: skipped (set REDIS_ADDR to enable)")
		return
	}
	dbIdx, _ := strconv.Atoi(envOr("REDIS_DB", "0"))
	cache, err := database.OpenRedisOpts(addr, os.Getenv("REDIS_PASS"), dbIdx, database.CacheOptions{
		RedisPoolSize: 8,
	})
	if err != nil {
		fmt.Println("redis:", err)
		return
	}
	defer cache.Close()

	key := "common:database:example"
	if err := cache.Set(key, "pong", time.Minute); err != nil {
		fmt.Println("redis set:", err)
		return
	}
	v, err := cache.Get(key)
	if err != nil {
		fmt.Println("redis get:", err)
		return
	}
	fmt.Println("redis get:", v)

	err = cache.WithRedisPipeline(context.Background(), func(pipe redis.Pipeliner) error {
		pipe.Set(context.Background(), key+":a", "1", time.Minute)
		pipe.Set(context.Background(), key+":b", "2", time.Minute)
		return nil
	})
	if err != nil {
		fmt.Println("redis pipeline:", err)
		return
	}
	got, err := cache.MGet([]string{key + ":a", key + ":b", key + ":missing"})
	if err != nil {
		fmt.Println("redis mget:", err)
		return
	}
	fmt.Printf("redis mget: %v\n", got)
	_ = cache.MDel([]string{key, key + ":a", key + ":b"})
	fmt.Println("redis ok")
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
