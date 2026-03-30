package response

import "www.offcn.com/caiji/config"

type SysConfigResponse struct {
	Config config.Server `json:"config"`
}
