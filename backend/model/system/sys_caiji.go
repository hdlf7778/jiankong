package system

type SysCaiji struct {
	Nodeid        int    `json:"nodeid"`
	Name          string `json:"name"`
	Urlpage       string `json:"urlpage"`
	Typename      string `json:"typename"`
	Areaid        int    `json:"areaid"`
	Cityid        int    `json:"cityid"`
	Flag          int    `json:"flag"`
	Lastdate      int    `json:"lastdate"`
	Httpstatus    int    `json:"httpstatus"`
	Node_status   int    `json:"node_status"`
	Weight        int    `json:"weight"`
	Corr_username string `json:"corr_username"`
	Corr_time     int    `json:"corr_time"`
	Corr_userid   int    `json:"corr_userid"`
	Page_base     string `json:"page_base"`
	Add_username  string `json:"add_username"`
	Add_time      int    `json:"add_time"`
	Disabled      int    `json:"disabled"`
	Comment       string `json:"comment"`
}

type SysNode struct {
	SysCaiji
	AreaName string `json:"areaName"`
}

type SysNodeInfo struct {
	Nodeid        int    `json:"nodeid" gorm:"primarykey"`
	Name          string `json:"name"`
	Urlpage       string `json:"urlpage"`
	Flag          int    `json:"flag"`
	Sourcetype    int    `json:"sourcetype"`
	Weight        int    `json:"weight"`
	Range         string `json:"range"`
	Content_range string `json:"content_range"`
	Content_tag   string `json:"content_tag"`
	Rules         string `json:"rules"`
	Json_rule     string `json:"json_rule"`
	Node_status   string `json:"node_status"`
	Page_base     string `json:"page_base"`
	Sourcecharset string `json:"sourcecharset"`
	Httpstatus    int    `json:"httpstatus"`
	Corr_username string `json:"corr_username"`
	Corr_time     int    `json:"corr_time"`
	Corr_userid   int    `json:"corr_userid"`
	Areaid        int    `json:"areaid"`
	Cityid        int    `json:"cityid"`
	Typename      string `json:"typename"`
	Add_userid    int    `json:"add_userid"`
	Add_username  string `json:"add_username"`
	Add_time      int    `json:"add_time"`
	Disabled      int    `json:"disabled"`
	Comment       string `json:"comment"`
}

func (SysNodeInfo) TableName() string {
	return "all_collection_node"
}

func (SysCaiji) TableName() string {
	return "all_collection_node"
}
