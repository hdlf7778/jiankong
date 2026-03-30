package system

import (
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/system"
)

type YearsService struct{}

func (y *YearsService) List() ([]system.Years, error) {
	var list []system.Years
	err := global.GVA_DB.Order("id DESC").Where("disabled = 0").Find(&list).Error
	return list, err
}

// Add 添加
func (y *YearsService) Add(info *system.Years) error {
	return global.GVA_DB.Create(info).Error
}

// GetOneById 通过ID查询信息
func (y *YearsService) GetOneById(id int) (info system.Years, e error) {
	e = global.GVA_DB.Where("id = ?", id).First(&info).Error
	return
}

// Edit 修改
func (y *YearsService) Edit(info *system.Years) error {
	return global.GVA_DB.Model(&system.Years{}).Where("id = ?", info.Id).Updates(map[string]interface{}{"name": info.Name, "disabled": info.Disabled}).Error
}

// IsExistName 判断年否是否已经存在
func (y *YearsService) IsExistName(name string) bool {
	var info system.Years
	global.GVA_DB.Where("name = ?", name).First(&info)
	if info.Id > 0 {
		return true
	}
	return false
}
