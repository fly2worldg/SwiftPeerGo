package http_server

import (
	"fmt"
	"net/http"
)

// 启动 http 主服务
func StartHttpServer() {
	http.HandleFunc("/index.m3u", handler)
	err := http.ListenAndServe(":6379", nil)
	if err == nil {
		fmt.Println("start http server failed!!!")
		panic(err)
	}

}
func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, World!")
}
