/*
@Time : 2023/4/8 09:43
@Author : yhb
@File : sys_category
@Software: GoLand
*/
package system

import "www.offcn.com/caiji/global"

type SysCategory struct {
	global.GVA_MODEL
	Catname   string `json:"catname" gorm:"comment:栏目名称"`
	Pid       int    `json:"pid" gorm:"comment:父ID"`
	Listorder int    `json:"listorder" gorm:"comment:排序"`
	Typeid    int    `json:"typeid" gorm:"comment:考试类型ID"`
}

func (SysCategory) TableName() string {
	return "sys_category"
}
