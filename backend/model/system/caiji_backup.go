/*
@Time : 2023/11/14 15:15
@Author : yhb
@File : caiji_backup
@Software: GoLand
*/
package system

type CaijiBackup struct {
	Id            int    `json:"id"`
	Title         string `json:"title"`
	Url           string `json:"url"`
	Time          int    `json:"time"`
	Add_time      int    `json:"add_time"`
	Url_md5       string `json:"url_md5"`
	Nodeid        int    `json:"nodeid"`
	Is_receive    int    `json:"is_receive"`
	Receive_name  string `json:"receive_name"`
	Receive_time  int    `json:"receive_time"`
	Typejobid     int    `json:"typejobid"`
	Typejobids    string `json:"typejobids"`
	Is_publish    int    `json:"is_publish"`
	Publish_name  string `json:"publish_name"`
	Disabled_name string `json:"disabled_name"`
	Allcatid      string `json:"allcatid"`
	Allparenttype string `json:"allparenttype"`
	Areaid        int    `json:"-"`
	Cityid        int    `json:"-"`
	Status        int    `json:"-"`
}

func (CaijiBackup) TableName() string {
	return "coll_backup"
}
