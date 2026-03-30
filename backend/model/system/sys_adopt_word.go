/*
@Time : 2023/9/26 10:23
@Author : yhb
@File : sys_adopt_word
@Software: GoLand
*/
package system

import (
	"www.offcn.com/caiji/global"
)

type AdoptWord struct {
	global.GVA_MODEL
	Name         string        `json:"name" gorm:"comment:关键词名称"`
	Type         string        `json:"type" gorm:"type:enum('1','2','3');default:'1';comment:1栏目、2项目、3组合"`
	Listorder    uint          `json:"listorder" gorm:"type:smallint;default:0;comment:排序字段"`
	AdoptRelates []AdoptRelate `gorm:"foreignKey:AdoptWordId;references:ID"`
}

type AdoptRelate struct {
	AdoptWordId uint `json:"adoptWordId" gorm:"not null;comment:认领词ID"`
	CatId       uint `json:"catid" gorm:"comment:栏目ID"`
}
