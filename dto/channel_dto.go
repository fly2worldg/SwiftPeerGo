package dto

// 频道接口
type ChannelDto struct {
	Cid       string `json:"code"`
	Cname     string `json:"cname"`
	Cgroup    string `json:"cgroup"`
	Hls       string `json:"hls"`
	UserAgent string `json:"user_agent"`
}
