// Package database 提供 SQL（MySQL / SQLite / PostgreSQL）与 KV（Redis / LevelDB / Memory）封装。
//
// # SQL
//
//	db, err := database.OpenSQLite("file:demo.db")
//	db, err = database.OpenPostgres(database.PostgresDSN("127.0.0.1:5432", "u", "p", "db", ""))
//	err = db.InTx(ctx, nil, func(tx *sql.Tx) error { ... })
//
// 可选 AutoReconnect：健康检查失败后自动重建连接（见 SQLOptions）。
//
// Scan 辅助：ScanRow / Exists / Count / ForEachRow；迁移：Migrate / RollbackLast。
//
// # KV
//
//	mem := &database.MemoryKV{}
//	mem.Constructor()
//	var store database.KVStore = mem
//	_ = store.Set("k", "v", 0)
//
// 批量：KVBatch（MGet/MSet/MDel）；Redis 可用 WithRedisPipeline。
//
// Redis / LevelDB 通过 CacheProxy 实现同一接口。
//
// # Examples
//
//	go run ./database/examples/sqlite
//	go run ./database/examples/migrate
//	go run ./database/examples/kv
//	go run ./database/examples/remote   # 需设置 MYSQL_* / POSTGRES_* / REDIS_* 环境变量
package database
