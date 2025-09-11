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
	// 请求原源
	channelDto := util.TurnOriginChannel(channel)
	url := channelDto.Hls
	ua := channelDto.UserAgent
	fmt.Println("-------->", url, "--->", ua)

	//util.HttpTo(url, ua)

}
