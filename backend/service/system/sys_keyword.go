package system

import (
	"fmt"
	"strings"

	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/system"
	"www.offcn.com/caiji/model/system/request"
)

type KeywordService struct {
}

// GetKeywordByCat 根据栏目获关键词
func (k *KeywordService) GetKeywordByCat(info request.KeywordSearch) system.KeywordList {
	catService := new(CatService)
	cats := catService.GetParentCat(info.Catid)

	db := global.GVA_DB.Model(&system.KeywordList{})
	typeid, catid := 0, 0
	for ck, v := range cats {
		if ck == 0 {
			typeid = v.Id
		}
		if ck == 1 {
			catid = v.Id
		}
	}
	db.Where("typeid = ?", typeid)
	if catid > 0 {
		db.Where("catid = ?", catid)
	}

	var keywords system.KeywordList
	db.First(&keywords)
	if typeid == 500 {
		keywords.Keywords = "全国" + keywords.Keywords
	} else if info.Areaid > 0 {
		areaService := new(AreaService)
		area := areaService.GetAreaInfo(info.Areaid)
		keywords.Keywords = area.Name + strings.ReplaceAll(keywords.Keywords, ",", ","+area.Name)

	}
	return keywords
}

// GetKeywordList 获取关键词列表
func (k *KeywordService) GetKeywordList(info request.KeywordList) (KeywordList []system.KeywordList, total int64, err error) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	orderKey := info.OrderKey
	order := info.Desc

	if order {
		orderKey += " DESC"
	} else {
		orderKey += " ASC"
	}
	db := global.GVA_DB.Model(&system.KeywordList{})
	if info.Typeid > 0 {
		db.Where("typeid = ?", info.Typeid)
	}
	if info.Catid > 0 {
		db.Where("catid = ?", info.Catid)
	}
	if len(info.Keywords) > 0 {
		db.Where("keywords like ?", "%"+info.Keywords+"%")
	}

	err = db.Count(&total).Error
	if err != nil {
		return
	}

	err = db.Order(orderKey).Limit(limit).Offset(offset).Find(&KeywordList).Error
	return
}

// SaveKeyword 保存关键词数据
func (k *KeywordService) SaveKeyword(data system.KeywordList) (err error) {
	db := global.GVA_DB.Model(&system.KeywordList{})
	if data.Id == 0 {
		err = db.Create(&data).Error
		return
	}
	fmt.Println(data)
	err = db.Where("id = ?", data.Id).Save(&data).Error
	return
}

// DeleteKeyword 删除关键词
func (k *KeywordService) DeleteKeyword(id int) (err error) {
	var keyword system.KeywordList
	keyword.Id = id
	db := global.GVA_DB.Model(&system.KeywordList{})
	err = db.Where("id = ?", id).Delete(keyword).Error
	return
}
