package system

import (
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/system"
)

type TypeService struct{}

// GetType 获取考试类型
func (t *TypeService) GetType() (interface{}, error) {
	var typeJob []system.Type
	db := global.GVA_DB.Model(&system.Type{})
	err := db.Order("disabled ASC").Order("sort ASC").Find(&typeJob).Error
	return typeJob, err
}

// AddType 添加考试类型
func (t *TypeService) AddType(typeJob *system.Type) error {
	db := global.GVA_DB.Model(&system.Type{})

	var err error
	if typeJob.Id == 0 {
		err = db.Create(typeJob).Error
	} else {
		err = db.Where("id = ?", typeJob.Id).Save(typeJob).Error
	}

	return err
}

// DelType 删除考试类型
func (t *TypeService) DelType(id int) error {
	var typeJob system.Type
	typeJob.Id = id
	db := global.GVA_DB.Model(&system.Type{})
	err := db.Where("id = ?", id).Delete(typeJob).Error
	return err
}
