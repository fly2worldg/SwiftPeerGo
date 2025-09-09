package main

import (
	"SwiftPeerGo/p2p"
	"fmt"
)

func main() {
	// 1. start http server
	//go http_server.StartHttpServer()
	fmt.Printf("start server: http://127.0.0.1:6379/index.m3u\n")

	// 2. start p2p client
	p2p.InitNode()
	p2p.StartChannel("p2p-tv://1687362346246840322")

	//select {}
}
