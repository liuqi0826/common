package database

import (
	"net/url"
	"strconv"
	"strings"
)

// MySQLDSN 构造 MySQL DSN。
// charset 为空时默认 utf8mb4，并启用 parseTime。
func MySQLDSN(address, user, password, dbName, charset string) string {
	if charset == "" {
		charset = "utf8mb4"
	}
	var b strings.Builder
	b.WriteString(user)
	b.WriteByte(':')
	b.WriteString(password)
	b.WriteString("@tcp(")
	b.WriteString(address)
	b.WriteString(")/")
	b.WriteString(dbName)
	b.WriteString("?charset=")
	b.WriteString(url.QueryEscape(charset))
	b.WriteString("&parseTime=true&loc=Local")
	return b.String()
}

// PostgresDSN 构造 PostgreSQL URL DSN（pgx 驱动）。
// sslmode 为空时默认 disable；address 形如 host:port（缺省端口 5432）。
func PostgresDSN(address, user, password, dbName, sslmode string) string {
	if sslmode == "" {
		sslmode = "disable"
	}
	if !strings.Contains(address, ":") {
		address = address + ":5432"
	}
	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(user, password),
		Host:   address,
		Path:   "/" + dbName,
	}
	q := url.Values{}
	q.Set("sslmode", sslmode)
	u.RawQuery = q.Encode()
	return u.String()
}

// RedisAddr 将 host 与 port 格式化为 addr。
func RedisAddr(host string, port int) string {
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		return host
	}
	return host + ":" + strconv.Itoa(port)
}
