package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/liuqi0826/common/network"
)

func main() {
	const addr = "example-chan"
	ln, err := network.ListenChan(addr, network.ListenOptions{})
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	go func() {
		c, err := ln.Accept(ctx)
		if err != nil {
			log.Println("accept:", err)
			return
		}
		defer c.Close()
		for i := 0; i < 2; i++ {
			msg, err := c.Read()
			if err != nil {
				log.Println("read:", err)
				return
			}
			fmt.Printf("server got %q\n", msg)
			if err := c.Send([]byte("echo:" + string(msg))); err != nil {
				return
			}
		}
	}()

	cli, err := network.DialChan(ctx, addr, network.DialOptions{})
	if err != nil {
		log.Fatal(err)
	}
	defer cli.Close()

	for _, s := range []string{"alpha", "beta"} {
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
