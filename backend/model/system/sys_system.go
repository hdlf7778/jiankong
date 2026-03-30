package system

import (
	"www.offcn.com/caiji/config"
)

// 配置文件结构体
type System struct {
	Config config.Server `json:"config"`
}
