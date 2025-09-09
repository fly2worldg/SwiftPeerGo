package util

import (
	"fmt"
)

// 向服务器请求初始源
func TurnOriginChannel(channel string) string {
	url := "http://paotui.su8tu.com/prod-api/turn?channel=" + channel
	data := HttpTo(url)

	if data.Code != 200 {
		fmt.Println(data.Code, data.Msg)
		panic(fmt.Sprintf("报错: %s", data.Code))
	}

	return data.Data
}
