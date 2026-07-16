package network

import (
	"crypto/tls"
	"log/slog"
	"net"
	"net/http"
	"time"
)

// FrameMode TCP 成帧方式。
type FrameMode int

const (
	// FrameLengthPrefix 4 字节大端长度前缀 + payload（默认）。
	FrameLengthPrefix FrameMode = iota
	// FrameRaw 原始字节流，每次 Read 最多读 ReadBuffer 字节；调用方自管边界。
	FrameRaw
)

// DialOptions 客户端拨号选项。
type DialOptions struct {
	// Token 握手口令。TCP/Chan：作为第一条业务消息；UDP：首包内容；WS：query 参数 token。
	Token string
	// Timeout 拨号超时；<=0 时默认 10s。
	Timeout time.Duration
	// TLS 非 nil 时启用 TLS（TCP / WSS）。
	TLS *tls.Config
	// Frame TCP 成帧；仅 DialTCP 有效。
	Frame FrameMode
	// ReadBuffer / WriteBuffer 内部队列容量；<=0 默认 64。
	ReadBuffer  int
	WriteBuffer int
	// HeartbeatInterval >0 时周期性发送 ping（两字节 {0,0}）。
	HeartbeatInterval time.Duration
	// HeartbeatTimeout >0 时若超过该时长无入站数据则关闭连接。
	HeartbeatTimeout time.Duration
	// Logger 可选；nil 时使用 utils.DefaultLogger。
	Logger *slog.Logger
}

// ListenOptions 服务端监听选项。
type ListenOptions struct {
	// Path WebSocket 路径；空则 "/"。
	Path string
	// TLS 非 nil 时 HTTPS/WSS 或 TCP TLS。
	TLS *tls.Config
	// CertFile / KeyFile 若 TLS==nil 且二者非空，则从文件加载证书（WS/TCP TLS）。
	CertFile string
	KeyFile  string
	// Frame TCP 成帧。
	Frame FrameMode
	// ReadBuffer / WriteBuffer 连接队列容量。
	ReadBuffer  int
	WriteBuffer int
	// UDPPortMin / UDPPortMax 会话端口分配范围；默认 5000–60000。
	UDPPortMin int
	UDPPortMax int
	// VerifyTCP 在接入后、进入会话前校验首条成帧消息（token）；返回 error 则断开。
	VerifyTCP func(conn net.Conn, token []byte) error
	// VerifyUDP 校验首包；false 则忽略。
	VerifyUDP func(addr string, token []byte) bool
	// VerifyHTTP WebSocket Upgrade 前校验请求。
	VerifyHTTP func(r *http.Request) bool
	// CheckOrigin WebSocket Origin 检查；nil 时拒绝一切带 Origin 的跨站（无 Origin 放行）。
	CheckOrigin func(r *http.Request) bool
	// HeartbeatInterval / HeartbeatTimeout 应用到 Accept 得到的 Connector。
	HeartbeatInterval time.Duration
	HeartbeatTimeout  time.Duration
	Logger            *slog.Logger
}

func normalizeDial(o DialOptions) DialOptions {
	if o.Timeout <= 0 {
		o.Timeout = 10 * time.Second
	}
	if o.ReadBuffer <= 0 {
		o.ReadBuffer = 64
	}
	if o.WriteBuffer <= 0 {
		o.WriteBuffer = 64
	}
	return o
}

func normalizeListen(o ListenOptions) ListenOptions {
	if o.Path == "" {
		o.Path = "/"
	}
	if o.ReadBuffer <= 0 {
		o.ReadBuffer = 64
	}
	if o.WriteBuffer <= 0 {
		o.WriteBuffer = 64
	}
	if o.UDPPortMin <= 0 {
		o.UDPPortMin = 5000
	}
	if o.UDPPortMax <= 0 || o.UDPPortMax < o.UDPPortMin {
		o.UDPPortMax = 60000
	}
	return o
}

// heartbeatPing 应用层心跳载荷（过滤不投递给用户 Read）。
var heartbeatPing = []byte{0, 0}

func isHeartbeat(b []byte) bool {
	return len(b) == 2 && b[0] == 0 && b[1] == 0
}
