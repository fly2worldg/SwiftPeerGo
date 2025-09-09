package p2p

import (
	"SwiftPeerGo/util"
	"fmt"
)

// 初始化节点
func InitNode() {
	fmt.Println("init p2p node...")

}

// 开始播放 频道
func StartChannel(channel string) {
	//protocols.StartMqttClient()

	// todo 请求原源
	//url := util.TurnOriginChannel(channel)
	url := "http://paotui.su8tu.com/migu/migu/673168140.m3u"

	util.HttpTo(url)

}
