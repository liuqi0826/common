// Package network 提供二进制会话连接：TCP（定长帧）、UDP（握手会话）、WebSocket、进程内 Chan。
//
// # 快速开始
//
//	ln, _ := network.ListenTCP("127.0.0.1:0", network.ListenOptions{})
//	go func() {
//	    c, _ := ln.Accept(context.Background())
//	    msg, _ := c.Read()
//	    _ = c.Send(msg) // echo
//	}()
//	client, _ := network.DialTCP(ctx, ln.Addr().String(), network.DialOptions{})
//	_ = client.Send([]byte("hi"))
//
// # 握手约定
//
//   - TCP / Chan：DialOptions.Token 作为第一条用户消息发送；ListenOptions.VerifyTCP 可在建连后
//     消费并校验首帧（通过后该 token 不再投递给 Accept 侧 Read）。
//   - UDP：客户端向监听口发送 token（空则发送单空格）；服务端分配会话端口并回写 "host:port"；
//     客户端改连会话口。端口范围由 UDPPortMin/UDPPortMax 控制。
//   - WebSocket：Token 写入 URL query 的 token 参数；VerifyHTTP / CheckOrigin 可选。
//
// # 心跳
//
// HeartbeatInterval >0 时发送两字节 {0,0}；对端收到后不会投递给 Read，只刷新空闲计时。
// HeartbeatTimeout >0 时超时无入站则关闭并派发 IO_ERROR。
//
// # Examples
//
//	go run ./network/examples/echo
//	go run ./network/examples/chan
//	go run ./network/examples/ws
package network
