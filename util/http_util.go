package util

import (
	"SwiftPeerGo/dto"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// http 请求,返回 json
func HttpTo(url string, ua string) dto.ResponseDto {
	// 1. 创建请求
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		panic(err)
	}

	// 2. 添加请求头
	req.Header.Add("User-Agent", ua)

	// 3. 发送（默认 Client 会自动跟随重定向）
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	fmt.Println("HttpTo -> http status:", resp.Status)
	var data dto.ResponseDto // 万能容器
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		log.Fatal(err)
	}
	fmt.Println(data)

	//body, _ := io.ReadAll(resp.Body)
	//fmt.Println("body--->", string(body))
	//return string(body)

	return data
}

func DownloadFile() {

}
