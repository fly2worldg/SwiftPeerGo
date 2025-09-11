package util

import (
	"SwiftPeerGo/config"
	"SwiftPeerGo/dto"
	"encoding/json"
	"fmt"
	"strings"
)

// 向服务器请求初始源
func TurnOriginChannel(channel string) dto.ChannelDto {
	channelId := strings.ReplaceAll(channel, config.PROTOCOL_FIX, "")
	url := "https://paotui.su8tu.com/go-admin/channel_by_cid?cid=" + channelId
	data := HttpTo(url, "okhttp")

	if data.Code != 200 {
		fmt.Println(data.Code, data.Msg)
		panic(fmt.Sprintf("报错: %s", data.Code))
	}

	// 转频道
	var ch dto.ChannelDto
	jsonData, _ := json.Marshal(data.Data)
	if err := json.Unmarshal(jsonData, &ch); err != nil {
		panic(err)
	}

	return ch
}
