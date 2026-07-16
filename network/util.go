package network

import (
	"context"
	"log/slog"
	"net"
	"net/url"
	"time"

	"github.com/liuqi0826/common/utils"
)

func loggerOf(l *slog.Logger) *slog.Logger {
	if l != nil {
		return l
	}
	return utils.DefaultLogger()
}

func appendQueryToken(rawURL, token string) (string, error) {
	if token == "" {
		return rawURL, nil
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return "", utils.Wrap(err, "parse ws url")
	}
	q := u.Query()
	q.Set("token", token)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func closeQuiet(c interface{ Close() error }) {
	if c != nil {
		_ = c.Close()
	}
}

func waitAccept(ctx context.Context, ch <-chan *Connector, closed <-chan struct{}) (*Connector, error) {
	select {
	case <-ctx.Done():
		if ctx.Err() == context.DeadlineExceeded {
			return nil, utils.Wrap(ErrTimeout, "accept")
		}
		return nil, utils.Wrap(ctx.Err(), "accept")
	case <-closed:
		return nil, ErrClosed
	case c, ok := <-ch:
		if !ok || c == nil {
			return nil, ErrClosed
		}
		return c, nil
	}
}

func resolveUDPAddr(address string) (*net.UDPAddr, error) {
	addr, err := net.ResolveUDPAddr("udp", address)
	if err != nil {
		return nil, utils.Wrap(err, "resolve udp")
	}
	return addr, nil
}

func deadlineOf(ctx context.Context) time.Time {
	if dl, ok := ctx.Deadline(); ok {
		return dl
	}
	return time.Time{}
}
