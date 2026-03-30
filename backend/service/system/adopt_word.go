/*
@Time : 2023/9/26 15:07
@Author : yhb
@File : adopt_word
@Software: GoLand
*/
package system

import (
	"fmt"
	"strings"
	"time"
	"www.offcn.com/caiji/global"
	"www.offcn.com/caiji/model/system"
	"www.offcn.com/caiji/model/system/request"
)

type AdoptWordService struct {
}

// Listorder 排序
func (a *AdoptWordService) Listorder(info request.AdoptWord) error {
	err := global.GVA_DB.Model(&system.AdoptWord{}).Where("id = ?", info.ID).Update("listorder", info.Listorder).Error
	return err
}

func (a *AdoptWordService) GetWordList(info request.AdoptWord) ([]system.AdoptWord, int64) {
	limit := info.PageSize
	offset := info.PageSize * (info.Page - 1)
	orderKey := info.OrderKey
	order := info.Desc
	var wordList []system.AdoptWord
	var total int64
	db := global.GVA_DB.Model(&system.AdoptWord{})
	if info.Name != "" {
		db.Where("name like ?", "%"+info.Name+"%")
	}
	if info.Type != "" {
		db.Where("type = ?", info.Type)
	}
	if len(info.CatId) > 0 {
		var relates []system.AdoptRelate
		global.GVA_DB.Where("cat_id in ?", info.CatId).Find(&relates)
		fmt.Println(relates)
		var aid []int
		for _, v := range relates {
			aid = append(aid, int(v.AdoptWordId))
		}
		fmt.Println(aid)
		db.Where("id in ?", aid)
	}
	db.Count(&total)

	orderSort := " DESC"
	if !order {
		orderSort = " ASC"
	}

	if strings.Contains(orderKey, ",") {
		orderKeys := strings.Split(orderKey, ",")
		for _, v := range orderKeys {
			db.Order(v + orderSort)
		}
	} else {
		db.Order(orderKey + orderSort)
	}

	db.Limit(limit).Offset(offset).Preload("AdoptRelates").Find(&wordList)
	return wordList, total
}

func (a *AdoptWordService) AddWord(info request.AdoptWord) error {
	var word system.AdoptWord
	if info.CreatedAt.Unix() == 0 {
		word.CreatedAt = time.Now()
		word.UpdatedAt = time.Now()
	} else {
		word.CreatedAt = info.CreatedAt
		word.UpdatedAt = info.UpdatedAt
	}
	word.Name = info.Name
	word.Type = info.Type

	if err := global.GVA_DB.Create(&word).Error; err != nil {
		return err
	}

	var relates []system.AdoptRelate
	for _, v := range info.CatId {
		relates = append(relates, system.AdoptRelate{AdoptWordId: word.ID, CatId: uint(v)})
	}
	if err := global.GVA_DB.Create(&relates).Error; err != nil {
		return err
	}

	return nil
}

func (a *AdoptWordService) EditWord(info request.AdoptWord) error {
	var word system.AdoptWord
	word.ID = uint(info.Id)
	word.Name = info.Name
	word.Type = info.Type
	word.UpdatedAt = time.Now()

	if err := global.GVA_DB.Updates(word).Error; err != nil {
		return err
	}

	if err := a.deleteRelate([]int{info.Id}); err != nil {
		return err
	}

	var relates []system.AdoptRelate
	for _, v := range info.CatId {
		relates = append(relates, system.AdoptRelate{AdoptWordId: word.ID, CatId: uint(v)})
	}
	if err := global.GVA_DB.Create(&relates).Error; err != nil {
		return err
	}
	return nil
}

func (a *AdoptWordService) deleteRelate(ids []int) error {
	var relates []system.AdoptRelate
	if err := global.GVA_DB.Find(&relates, "adopt_word_id in ?", ids).Delete(&relates).Error; err != nil {
		return err
	}
	return nil
}

func (a *AdoptWordService) DelWord(ids []int) error {
	var words []system.AdoptWord
	if err := global.GVA_DB.Find(&words, "id in ?", ids).Delete(&words).Error; err != nil {
		return err
	}

	if err := a.deleteRelate(ids); err != nil {
		return err
	}
	return nil
}
