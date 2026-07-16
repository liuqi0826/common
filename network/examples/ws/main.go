package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/liuqi0826/common/network"
)

func main() {
	ln, err := network.ListenWS("127.0.0.1:0", network.ListenOptions{
		Path:        "/ws",
		CheckOrigin: func(*http.Request) bool { return true },
	})
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	go func() {
		c, err := ln.Accept(ctx)
		if err != nil {
			log.Println("accept:", err)
			return
		}
		defer c.Close()
		msg, err := c.Read()
		if err != nil {
			log.Println("read:", err)
			return
		}
		fmt.Printf("server got %q\n", msg)
		_ = c.Send([]byte("ws-pong"))
	}()

	url := "ws://" + ln.Addr().String() + "/ws"
	cli, err := network.DialWS(ctx, url, network.DialOptions{Token: "demo"})
	if err != nil {
		log.Fatal(err)
	}
	defer cli.Close()

	if err := cli.Send([]byte("ws-ping")); err != nil {
		log.Fatal(err)
	}
	msg, err := cli.Read()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("client got %q\n", msg)
}
