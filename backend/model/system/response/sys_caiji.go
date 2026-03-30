package response

import "www.offcn.com/caiji/model/system"

type NodeList struct {
	Node system.SysCaiji `json:"node"`
}

type CaijiListResponse struct {
	system.SysCaijiList
	Name     string `json:"name"`
	AreaName string `json:"area_name"`
	Typename string `json:"typename"`
	Catname  string `json:"catname"`
	Tagname  string `json:"tagname"`
}

type BackupListResponse struct {
	system.CaijiBackup
	Name     string `json:"name"`
	AreaName string `json:"area_name"`
	Typename string `json:"typename"`
	Catname  string `json:"catname"`
	Tagname  string `json:"tagname"`
}
