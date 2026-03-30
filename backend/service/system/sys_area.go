package system

import (
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/system"
)

type AreaService struct{}

// GetAreaInfo 获取地区信息
func (a *AreaService) GetAreaInfo(areaid int) system.Area {
	db := global.GVA_DB.Model(&system.Area{})
	var area system.Area
	db.Where("areaid = ?", areaid).First(&area)
	return area
}

// EditArea 修改一个地区
func (a *AreaService) EditArea(area *system.Area) error {
	db := global.GVA_DB.Model(&system.Area{})
	err := db.Where("areaid = ?", area.Areaid).Save(area).Error
	return err
}

// DelArea 删除一个地区
func (a *AreaService) DelArea(areaid int) error {
	var area system.Area
	area.Areaid = areaid
	db := global.GVA_DB.Model(&system.Area{})
	err := db.Where("areaid = ?", areaid).Delete(area).Error
	return err
}

// AddArea 增加一个地区
func (a *AreaService) AddArea(area *system.Area) error {
	db := global.GVA_DB.Model(&system.Area{})
	err := db.Create(area).Error
	return err
}

// GetAll 获取全部的地区
func (a *AreaService) GetAll() (areas []system.Area, err error) {
	db := global.GVA_DB.Model(&system.Area{})
	err = db.Where("disabled = ?", 0).Find(&areas).Error
	return
}

func (a *AreaService) GetArea(areaId, cityId int) []system.Area {
	db := global.GVA_DB.Model(&system.Area{})
	var Areas []system.Area
	err := db.Where("areaid in (?,?)", areaId, cityId).Find(&Areas).Error
	if err != nil || len(Areas) == 0 {
		return nil
	}
	return Areas
}

// GetProvinceList 获取省份列表
func (a *AreaService) GetProvinceList() interface{} {
	db := global.GVA_DB.Model(&system.Area{})
	var Areas []system.Area
	err := db.Where("parentid = 0").Find(&Areas).Error
	if err != nil {
		return nil
	}
	return Areas
}

// GetCityListByPid 返回省份对应城市列表
func (a *AreaService) GetCityListByPid(areaid int) interface{} {
	db := global.GVA_DB.Model(&system.Area{})
	var Areas []system.Area
	err := db.Where("parentid = ?", areaid).Find(&Areas).Error
	if err != nil {
		return nil
	}
	return Areas
}

// GetAreasByIDList 根据 Areaid 列表批量查询地区
func (a *AreaService) GetAreasByIDList(ids []int) ([]system.Area, error) {
	db := global.GVA_DB.Model(&system.Area{})
	var areas []system.Area
	err := db.Where("areaid IN ?", ids).Find(&areas).Error
	return areas, err
}
