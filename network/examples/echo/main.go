package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/liuqi0826/common/network"
)

func main() {
	ln, err := network.ListenTCP("127.0.0.1:0", network.ListenOptions{})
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
		for {
			msg, err := c.Read()
			if err != nil {
				return
			}
			fmt.Printf("server got %q\n", msg)
			if err := c.Send(msg); err != nil {
				return
			}
		}
	}()

	cli, err := network.DialTCP(ctx, ln.Addr().String(), network.DialOptions{})
	if err != nil {
		log.Fatal(err)
	}
	defer cli.Close()

	for _, s := range []string{"hello", "network", "echo"} {
		if err := cli.Send([]byte(s)); err != nil {
			log.Fatal(err)
		}
		msg, err := cli.Read()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("client got %q\n", msg)
	}
}
