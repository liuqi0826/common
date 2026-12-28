package network

import (
	"context"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"
)

func TestChanRoundTrip(t *testing.T) {
	const addr = "test-chan-1"
	ln, err := ListenChan(addr, ListenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var serverConn *Connector
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		c, err := ln.Accept(ctx)
		if err != nil {
			t.Errorf("accept: %v", err)
			return
		}
		serverConn = c
	}()

	client, err := DialChan(ctx, addr, DialOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	wg.Wait()
	defer serverConn.Close()

	if err := client.Send([]byte("ping")); err != nil {
		t.Fatal(err)
	}
	msg, err := serverConn.Read()
	if err != nil || string(msg) != "ping" {
		t.Fatalf("server read: %v %q", err, msg)
	}
	if err := serverConn.Send([]byte("pong")); err != nil {
		t.Fatal(err)
	}
	msg, err = client.Read()
	if err != nil || string(msg) != "pong" {
		t.Fatalf("client read: %v %q", err, msg)
	}
}

func TestChanAddressOccupied(t *testing.T) {
	const addr = "test-chan-occ"
	ln, err := ListenChan(addr, ListenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	_, err = ListenChan(addr, ListenOptions{})
	if err == nil {
		t.Fatal("expected busy")
	}
}

func TestTCPEchoAndFrame(t *testing.T) {
	ln, err := ListenTCP("127.0.0.1:0", ListenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	go func() {
		c, err := ln.Accept(ctx)
		if err != nil {
			return
		}
		defer c.Close()
		for {
			msg, err := c.Read()
			if err != nil {
				return
			}
			_ = c.Send(msg)
		}
	}()

	client, err := DialTCP(ctx, ln.Addr().String(), DialOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()

	if err := client.Send([]byte("aa")); err != nil {
		t.Fatal(err)
	}
	if err := client.Send([]byte("bbb")); err != nil {
		t.Fatal(err)
	}
	m1, err := client.Read()
	if err != nil || string(m1) != "aa" {
		t.Fatalf("m1: %v %q", err, m1)
	}
	m2, err := client.Read()
	if err != nil || string(m2) != "bbb" {
		t.Fatalf("m2: %v %q", err, m2)
	}
}

func TestTCPTokenVerify(t *testing.T) {
	ln, err := ListenTCP("127.0.0.1:0", ListenOptions{
		VerifyTCP: func(_ net.Conn, token []byte) error {
			if string(token) != "secret" {
				return ErrHandshake
			}
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	accepted := make(chan *Connector, 1)
	go func() {
		c, err := ln.Accept(ctx)
		if err == nil {
			accepted <- c
		}
	}()

	good, err := DialTCP(ctx, ln.Addr().String(), DialOptions{Token: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	defer good.Close()

	select {
	case c := <-accepted:
		defer c.Close()
		_ = good.Send([]byte("hi"))
		msg, err := c.Read()
		if err != nil || string(msg) != "hi" {
			t.Fatalf("after verify: %v %q", err, msg)
		}
	case <-ctx.Done():
		t.Fatal("accept timeout")
	}
}

func TestTCPAcceptCancel(t *testing.T) {
	ln, err := ListenTCP("127.0.0.1:0", ListenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, err = ln.Accept(ctx)
	if err == nil {
		t.Fatal("expected timeout")
	}
}

func TestTCPCloseRead(t *testing.T) {
	ln, err := ListenTCP("127.0.0.1:0", ListenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	ctx := context.Background()
	go func() {
		c, err := ln.Accept(ctx)
		if err != nil {
			return
		}
		time.Sleep(30 * time.Millisecond)
		_ = c.Close()
	}()
	cli, err := DialTCP(ctx, ln.Addr().String(), DialOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	_, err = cli.Read()
	if err == nil {
		t.Fatal("expected read error after peer close")
	}
}

func TestWSEcho(t *testing.T) {
	ln, err := ListenWS("127.0.0.1:0", ListenOptions{
		Path:        "/ws",
		CheckOrigin: func(*http.Request) bool { return true },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		c, err := ln.Accept(ctx)
		if err != nil {
			errCh <- err
			return
		}
		defer c.Close()
		msg, err := c.Read()
		if err != nil {
			errCh <- err
			return
		}
		errCh <- c.Send(msg)
	}()

	// 等待 HTTP Serve 就绪
	time.Sleep(20 * time.Millisecond)

	url := "ws://" + ln.Addr().String() + "/ws"
	cli, err := DialWS(ctx, url, DialOptions{Token: "t1"})
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	if err := cli.Send([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	msg, err := cli.Read()
	if err != nil || string(msg) != "hello" {
		t.Fatalf("%v %q", err, msg)
	}
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}

func TestUDPSession(t *testing.T) {
	ln, err := ListenUDP("127.0.0.1:0", ListenOptions{
		UDPPortMin: 20000,
		UDPPortMax: 21000,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		c, err := ln.Accept(ctx)
		if err != nil {
			errCh <- err
			return
		}
		defer c.Close()
		msg, err := c.Read()
		if err != nil {
			errCh <- err
			return
		}
		errCh <- c.Send(msg)
	}()

	cli, err := DialUDP(ctx, ln.Addr().String(), DialOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	if err := cli.Send([]byte("udp")); err != nil {
		t.Fatal(err)
	}
	msg, err := cli.Read()
	if err != nil || string(msg) != "udp" {
		t.Fatalf("%v %q", err, msg)
	}
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}

func TestHeartbeatFiltered(t *testing.T) {
	ln, err := ListenTCP("127.0.0.1:0", ListenOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	ctx := context.Background()

	ready := make(chan *Connector, 1)
	go func() {
		c, err := ln.Accept(ctx)
		if err != nil {
			return
		}
		ready <- c
	}()

	cli, err := DialTCP(ctx, ln.Addr().String(), DialOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	srv := <-ready
	defer srv.Close()

	if err := srv.Send(heartbeatPing); err != nil {
		t.Fatal(err)
	}
	msg, err := cli.Read()
	if err != nil || !isHeartbeat(msg) {
		t.Fatalf("heartbeat disabled: {0,0} should be delivered, got %v %q", err, msg)
	}
}

func TestHeartbeatFilteredWhenEnabled(t *testing.T) {
	ln, err := ListenTCP("127.0.0.1:0", ListenOptions{HeartbeatInterval: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	ctx := context.Background()

	ready := make(chan *Connector, 1)
	go func() {
		c, err := ln.Accept(ctx)
		if err != nil {
			return
		}
		ready <- c
	}()

	cli, err := DialTCP(ctx, ln.Addr().String(), DialOptions{HeartbeatInterval: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	srv := <-ready
	defer srv.Close()

	if err := srv.Send(heartbeatPing); err != nil {
		t.Fatal(err)
	}
	if err := srv.Send([]byte("real")); err != nil {
		t.Fatal(err)
	}
	msg, err := cli.Read()
	if err != nil || string(msg) != "real" {
		t.Fatalf("enabled heartbeat should be filtered: %v %q", err, msg)
	}
}

func TestRawFrameKeepsZeroBytes(t *testing.T) {
	ln, err := ListenTCP("127.0.0.1:0", ListenOptions{
		Frame:             FrameRaw,
		HeartbeatInterval: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	ctx := context.Background()

	ready := make(chan *Connector, 1)
	go func() {
		c, err := ln.Accept(ctx)
		if err != nil {
			return
		}
		ready <- c
	}()

	cli, err := DialTCP(ctx, ln.Addr().String(), DialOptions{Frame: FrameRaw, HeartbeatInterval: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()
	srv := <-ready
	defer srv.Close()

	if err := srv.Send([]byte{0, 0}); err != nil {
		t.Fatal(err)
	}
	done := make(chan []byte, 1)
	errCh := make(chan error, 1)
	go func() {
		msg, err := cli.Read()
		if err != nil {
			errCh <- err
			return
		}
		done <- msg
	}()
	select {
	case msg := <-done:
		if !isHeartbeat(msg) {
			t.Fatalf("raw frame payload = %q", msg)
		}
	case err := <-errCh:
		t.Fatal(err)
	case <-time.After(3 * time.Second):
		t.Fatal("raw frame {0,0} was swallowed")
	}
}
