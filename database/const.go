package database

const (
	DriverMySQL    = "mysql"
	DriverSQLite   = "sqlite" // modernc.org/sqlite
	DriverPostgres = "pgx"    // github.com/jackc/pgx/v5/stdlib
	DriverRedis    = "redis"
	DriverLevelDB  = "leveldb"
	DriverMemory   = "memory"
)

const (
	stateDisconnected = 0
	stateConnected    = 1
)
