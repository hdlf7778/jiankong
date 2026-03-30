/*
@Time : 2023/4/2 21:36
@Author : yhb
@File : sys_caiji_list
@Software: GoLand
*/
package system

import "www.offcn.com/caiji/model/db"

type SysCaijiList struct {
	Id                 int     `json:"id"`
	Title              string  `json:"title"`
	Url                string  `json:"url"`
	Time               int     `json:"time"`
	Add_time           int     `json:"add_time"`
	Url_md5            string  `json:"url_md5"`
	Nodeid             int     `json:"nodeid"`
	Is_receive         int     `json:"is_receive"`
	Receive_name       string  `json:"receive_name"`
	Receive_time       int     `json:"receive_time"`
	Typejobid          int     `json:"typejobid"`
	Typejobids         string  `json:"typejobids"`
	Is_publish         int     `json:"is_publish"`
	Publish_name       string  `json:"publish_name"`
	Disabled_name      string  `json:"disabled_name"`
	Allcatid           string  `json:"allcatid"`
	Allparenttype      string  `json:"allparenttype"`
	Areaid             int     `json:"-"`
	Cityid             int     `json:"-"`
	Status             int     `json:"-"`
	AttachmentType     db.JSON `json:"attachment_type"`
	AttachmentUrl      db.JSON `json:"attachment_url"`
	OctopusWebsiteName string  `json:"octopus_website_name"`
}

type CaijiContent struct {
	Id      int    `json:"id"`
	Url_md5 string `json:"url_md5"`
	Content string `json:"content"`
}

func (CaijiContent) TableName() string {
	return "all_collection_content_data"
}

func (SysCaijiList) TableName() string {
	return "all_collection_content"
}
