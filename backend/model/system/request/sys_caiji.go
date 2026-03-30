/*
@Time : 2023/4/2 09:47
@Author : yhb
@File : sys_caiji
@Software: GoLand
*/
package request

import "www.offcn.com/caiji/model/system"

type CaijiNode struct {
	SearchApiParams
	Nodeid        string `json:"nodeid"`
	Name          string `json:"name"`
	Flag          int    `json:"flag"`
	NodeStatus    int    `json:"nodeStatus"`
	HttpStatus    int    `json:"httpstatus"`
	Areaid        int    `json:"areaid"`
	Cityid        int    `json:"cityid"`
	Type          int    `json:"type"`
	LastDateStart int    `json:"lastDateStart"`
	LastDateEnd   int    `json:"lastDateEnd"`
	AddTimeStart  int    `json:"add_time_start"`
	AddTimeEnd    int    `json:"add_time_end"`
	AddUsername   string `json:"add_username"`
	Comment       string `json:"comment"`
}

type CaijiList struct {
	SearchApiParams
	Title          string  `json:"title"`
	Name           string  `json:"name"`
	CaijiTimeEnd   int     `json:"caijiTimeEnd"`
	CaijiTimeStart int     `json:"caijiTimeStart"`
	Adopt          int     `json:"adopt"`
	Disuse         int     `json:"disuse"`
	PubTimeStart   int     `json:"pubTimeStart"`
	PubTimeEnd     int     `json:"pubTimeEnd"`
	Areaids        [][]int `json:"areaids"`
	TypeJobId      []int   `json:"typejobid"`
	IsPublish      int     `json:"is_publish"`
	PublishName    string  `json:"publish_name"`
	ReceiveName    string  `json:"receive_name"`
	RTimeStart     int     `json:"rTimeStart"`
	RTimeEnd       int     `json:"rTimeEnd"`
	DisabledName   string  `json:"disabled_name"`
}

type Backup struct {
	SearchApiParams
	Title          string `json:"title"`
	Name           string `json:"name"`
	CaijiTimeEnd   int    `json:"caijiTimeEnd"`
	CaijiTimeStart int    `json:"caijiTimeStart"`
	Areaid         int    `json:"areaid"`
	Cityid         int    `json:"cityid"`
	TypeJobId      []int  `json:"typejobid"`
}

type CaijiNodeInfo struct {
	Node system.SysCaiji
}

type CaijiAdopt struct {
	Id         []int  `json:"id"`
	Adopt      int    `json:"adopt"`
	Disuse     int    `json:"disuse"`
	AdoptUser  string `json:"adopt_user"`
	AdoptTime  int    `json:"adopt_time"`
	DisuseUser string `json:"disuse_user"`
	Typejobids []int  `json:"typejobids"`
}

type CheckContent struct {
	Content string `json:"content"`
	Types   string `json:"types"`
}
