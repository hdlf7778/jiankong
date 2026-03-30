/*
@Time : 2023/9/7 11:47
@Author : yhb
@File : sys_disuse
@Software: GoLand
*/
package system

import (
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/system"
	"www.offcn.com/caiji/model/system/request"
)

type DisUseService struct{}

// GetInfoByName 通过排除词名称查找
func (d *DisUseService) GetInfoByName(keywords string) system.DisUseKeyword {
	var info system.DisUseKeyword
	global.GVA_DB.Where("keywords = ?", keywords).First(&info)
	return info
}

// Add 添加排除词
func (d *DisUseService) Add(info *system.DisUseKeyword) error {
	err := global.GVA_DB.Create(info).Error
	return err
}

// Edit 修改排除词
func (d *DisUseService) Edit(info system.DisUseKeyword) error {
	err := global.GVA_DB.Model(&system.DisUseKeyword{}).Where("id = ?", info.Id).Update("keywords", info.Keywords).Error
	return err
}

// Del 删除排除词
func (d *DisUseService) Del(ids []int) error {
	err := global.GVA_DB.Delete(system.DisUseKeyword{}, "id in ?", ids).Error
	return err
}

// List 获取弃用词管理列表
func (d *DisUseService) List(info request.DisUseSearch) (list []system.DisUseKeyword, total int64, err error) {
	db := global.GVA_DB.Model(&system.DisUseKeyword{})
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	orderKey := info.OrderKey
	order := info.Desc

	if order {
		orderKey += " DESC"
	} else {
		orderKey += " ASC"
	}
	if len(info.Name) > 0 {
		db.Where("keywords like ?", info.Name+"%")
	}
	db.Count(&total)

	err = db.Order(orderKey).Limit(limit).Offset(offset).Find(&list).Error
	return
}
